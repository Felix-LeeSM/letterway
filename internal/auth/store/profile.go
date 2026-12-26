package store

import (
	"context"
	"errors"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/jackc/pgx/v5"
)

type AdminUser struct {
	ID     string  `json:"id"`
	Name   *string `json:"name"`
	Handle *string `json:"handle"`
}

func (s Store) GetProfile(ctx context.Context, userID int64) (auth.Profile, error) {
	var p auth.Profile
	err := s.Pool.QueryRow(ctx, `SELECT display_name,handle,coalesce(city,''),coalesce(bio,''),interests,japanese_level,english_level
 FROM user_profiles WHERE user_id=$1`, userID).Scan(&p.Name, &p.Handle, &p.City, &p.Bio, &p.Interests, &p.Japanese, &p.English)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Profile{}, ErrNotFound
	}
	return p, err
}

func (s Store) SaveProfile(ctx context.Context, userID int64, p auth.Profile) error {
	interests := p.Interests
	if interests == nil {
		interests = []string{}
	}
	_, err := s.Pool.Exec(ctx, `INSERT INTO user_profiles(user_id,display_name,handle,city,bio,interests,japanese_level,english_level)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
 ON CONFLICT (user_id) DO UPDATE SET
 display_name=excluded.display_name,handle=excluded.handle,city=excluded.city,bio=excluded.bio,
 interests=excluded.interests,japanese_level=excluded.japanese_level,english_level=excluded.english_level`,
		userID, p.Name, p.Handle, p.City, p.Bio, interests, p.Japanese, p.English)
	if isConstraintError(err) {
		return ErrConflict
	}
	return err
}

func (s Store) CreateInvite(ctx context.Context, token string) error {
	_, err := s.Pool.Exec(ctx, "INSERT INTO invite_codes(code_hash,expires_at) VALUES($1,now()+interval '24 hours')", auth.Digest(token))
	if isConstraintError(err) {
		return ErrConflict
	}
	return err
}

func (s Store) CreateRecoveryCode(ctx context.Context, token string, userID int64) error {
	_, err := s.Pool.Exec(ctx, "INSERT INTO recovery_codes(code_hash,user_id,expires_at) VALUES($1,$2,now()+interval '15 minutes')", auth.Digest(token), userID)
	if isConstraintError(err) {
		return ErrConflict
	}
	return err
}

func (s Store) ListUsers(ctx context.Context) ([]AdminUser, error) {
	rows, err := s.Pool.Query(ctx, "SELECT u.id::text,display_name,handle FROM users u LEFT JOIN user_profiles ON u.id=user_id ORDER BY u.id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AdminUser])
}
