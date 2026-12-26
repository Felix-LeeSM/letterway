package store

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDenied   = errors.New("access denied")
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

func isConstraintError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (strings.HasPrefix(pgErr.Code, "23") || strings.HasPrefix(pgErr.Code, "22"))
}

type User struct {
	ID          int64
	Handle      []byte
	Credentials []webauthn.Credential
}

func (u User) WebAuthnID() []byte                         { return u.Handle }
func (u User) WebAuthnName() string                       { return "Hey Agent" }
func (u User) WebAuthnDisplayName() string                { return "Hey Agent" }
func (u User) WebAuthnCredentials() []webauthn.Credential { return u.Credentials }

type Store struct{ Pool *pgxpool.Pool }

func (s Store) Bootstrap(ctx context.Context, token string) error {
	if !auth.Valid(token) {
		return ErrDenied
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(48290176451)"); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO invite_codes(code_hash,expires_at,bootstrap)
 SELECT $1,now()+interval '15 minutes',true
 WHERE NOT EXISTS(SELECT FROM users)
 AND NOT EXISTS(SELECT FROM invite_codes WHERE bootstrap AND expires_at>now())`, auth.Digest(token))
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrDenied
		}
		return nil
	})
}

func (s Store) Preview(ctx context.Context, hash []byte) (User, error) {
	var u User
	err := s.Pool.QueryRow(ctx, `SELECT 0::bigint,NULL::bytea FROM invite_codes
 WHERE code_hash=$1 AND used_at IS NULL AND expires_at>now()
 UNION ALL SELECT user_id,passkey_handle FROM recovery_codes JOIN users ON users.id=user_id
 WHERE code_hash=$1 AND used_at IS NULL AND expires_at>now()`, hash).Scan(&u.ID, &u.Handle)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrDenied
	}
	return u, err
}

func (s Store) Session(ctx context.Context, token string) (auth.Account, error) {
	var a auth.Account
	if !auth.Valid(token) {
		return a, ErrDenied
	}
	err := s.Pool.QueryRow(ctx, `SELECT id,is_admin FROM users JOIN sessions ON user_id=id
 WHERE token_hash=$1 AND expires_at>now()`, auth.Digest(token)).Scan(&a.ID, &a.Admin)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrDenied
	}
	return a, err
}

func (s Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.Pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash=$1", auth.Digest(token))
	return err
}

func (s Store) Save(ctx context.Context, token string, session *webauthn.SessionData, codeHash []byte) error {
	_, err := s.Pool.Exec(ctx, "DELETE FROM ceremonies WHERE expires_at<=now()")
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO ceremonies(token_hash,session_data,code_hash,expires_at)
 VALUES ($1,$2,$3,now()+interval '5 minutes')`, auth.Digest(token), session, codeHash)
	return err
}

func (s Store) Take(ctx context.Context, token string) (webauthn.SessionData, []byte, error) {
	var session webauthn.SessionData
	var hash []byte
	err := s.Pool.QueryRow(ctx, `DELETE FROM ceremonies WHERE token_hash=$1 AND expires_at>now()
 RETURNING session_data,code_hash`, auth.Digest(token)).Scan(&session, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return session, nil, ErrDenied
	}
	return session, hash, err
}

func (s Store) Lookup(ctx context.Context, id, handle []byte) (webauthn.User, error) {
	u := User{Handle: handle}
	var c webauthn.Credential
	err := s.Pool.QueryRow(ctx, `SELECT u.id,c.credential FROM users u JOIN passkey_credentials c ON u.id=c.user_id
 WHERE c.id=$1 AND u.passkey_handle=$2`, id, handle).Scan(&u.ID, &c)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDenied
	}
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(id, c.ID) {
		return nil, ErrDenied
	}
	u.Credentials = []webauthn.Credential{c}
	return u, nil
}

func consume(ctx context.Context, tx pgx.Tx, hash, handle []byte) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, `UPDATE recovery_codes r SET used_at=clock_timestamp(),used_by=r.user_id
 FROM users u WHERE u.id=r.user_id AND u.passkey_handle=$2 AND code_hash=$1
 AND used_at IS NULL AND expires_at>clock_timestamp() RETURNING r.user_id`, hash, handle).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(48290176451)"); err != nil {
		return 0, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO users(passkey_handle,is_admin)
 SELECT $2,bootstrap FROM invite_codes WHERE code_hash=$1 AND used_at IS NULL AND expires_at>clock_timestamp()
 AND (NOT bootstrap OR NOT EXISTS(SELECT FROM users)) RETURNING id`, hash, handle).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrDenied
	}
	if err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `UPDATE invite_codes SET used_at=clock_timestamp(),used_by=$2
 WHERE code_hash=$1 AND used_at IS NULL AND expires_at>clock_timestamp()`, hash, id)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() != 1 {
		return 0, ErrDenied
	}
	return id, nil
}

func (s Store) Finish(ctx context.Context, u User, c *webauthn.Credential, hash []byte, token string) error {
	if c == nil || c.Authenticator.CloneWarning || !auth.Valid(token) {
		return ErrDenied
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var err error
		if hash != nil {
			u.ID, err = consume(ctx, tx, hash, u.Handle)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `INSERT INTO passkey_credentials(id,user_id,public_key,credential,sign_count)
 VALUES ($1,$2,$3,$4,$5)`, c.ID, u.ID, c.PublicKey, c, c.Authenticator.SignCount)
			if isConstraintError(err) {
				return ErrDenied
			}
		} else {
			tag, e := tx.Exec(ctx, `UPDATE passkey_credentials SET credential=$1,sign_count=$2
 WHERE id=$3 AND user_id=$4 AND (sign_count=0 OR sign_count<$2)`, c, c.Authenticator.SignCount, c.ID, u.ID)
			if e != nil {
				return e
			}
			if tag.RowsAffected() != 1 {
				return ErrDenied
			}
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO sessions(token_hash,user_id,authenticated_at,expires_at)
 VALUES($1,$2,now(),now()+interval '720 hours')`, auth.Digest(token), u.ID)
		return err
	})
}
