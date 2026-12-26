package objectstore

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Upload struct {
	id, full, thumb string
	width, height   int
}

type Store struct {
	Bucket *Bucket
	Pool   *pgxpool.Pool
}

func (s Store) Upload(ctx context.Context, img photos.Images) (Upload, error) {
	if s.Bucket == nil || s.Pool == nil {
		return Upload{}, errStorage
	}
	return s.Bucket.Upload(ctx, s.Pool, img)
}

func (b Bucket) Upload(ctx context.Context, pool *pgxpool.Pool, img photos.Images) (Upload, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	var u Upload
	if len(img.Full) == 0 || len(img.Thumbnail) == 0 {
		return u, errStorage
	}
	err := pool.QueryRow(ctx, "SELECT gen_random_uuid()::text").Scan(&u.id)
	if err != nil {
		return Upload{}, errStorage
	}
	u.full = "users/" + u.id + "/full.jpg"
	u.thumb = "users/" + u.id + "/thumb.jpg"
	u.width, u.height = img.Width, img.Height
	_, err = pool.Exec(ctx, `INSERT INTO object_deletions(object_key,upload_id,next_attempt_at,expires_at)
 SELECT key,$1,now()+interval '15 minutes',now()+interval '15 minutes' FROM unnest($2::text[]) AS key`, u.id, []string{u.full, u.thumb})
	if err != nil || b.put(ctx, u.full, img.Full) != nil || b.put(ctx, u.thumb, img.Thumbnail) != nil {
		return Upload{}, errStorage
	}
	return u, nil
}

func (u Upload) Attach(ctx context.Context, tx pgx.Tx, letter int64) error {
	if u.id == "" {
		return errStorage
	}
	var locked int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM (SELECT object_key FROM object_deletions WHERE upload_id=$1 AND object_key=ANY($2) ORDER BY object_key FOR UPDATE) AS batch`, u.id, []string{u.full, u.thumb}).Scan(&locked); err != nil || locked != 2 {
		return errStorage
	}
	tag, err := tx.Exec(ctx, `DELETE FROM object_deletions WHERE upload_id=$1 AND object_key=ANY($2)
 AND expires_at>clock_timestamp()`, u.id, []string{u.full, u.thumb})
	if err != nil || tag.RowsAffected() != 2 {
		return errStorage
	}
	_, err = tx.Exec(ctx, `INSERT INTO letter_photos(letter_id,source,object_key,thumb_object_key,width,height)
 VALUES($1,'user_upload',$2,$3,$4,$5)`, letter, u.full, u.thumb, u.width, u.height)
	if err != nil {
		return errStorage
	}
	return nil
}

const unreferenced = `NOT EXISTS (SELECT FROM letter_photos WHERE object_key=d.object_key OR thumb_object_key=d.object_key)`

func (b Bucket) CleanOne(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	found := false
	var failed bool
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var key string
		err := tx.QueryRow(ctx, `SELECT object_key FROM object_deletions d WHERE object_key LIKE 'users/%'
 AND expires_at<=now() AND next_attempt_at<=now() AND `+unreferenced+`
 ORDER BY next_attempt_at LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&key)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return errStorage
		}
		var safe bool
		if err = tx.QueryRow(ctx, `SELECT `+unreferenced+` FROM object_deletions d WHERE object_key=$1`, key).Scan(&safe); err != nil || !safe {
			return errStorage
		}
		found = true
		_, err = b.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: &key})
		if err != nil {
			failed = true
			_, err = tx.Exec(ctx, `UPDATE object_deletions SET retry_count=retry_count+1,
 next_attempt_at=now()+interval '1 minute'*power(2,least(retry_count,10)) WHERE object_key=$1`, key)
		} else {
			_, err = tx.Exec(ctx, "DELETE FROM object_deletions WHERE object_key=$1", key)
		}
		return err
	})
	if failed || err != nil {
		return found, errStorage
	}
	return found, nil
}

func (b Bucket) Reconcile(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	pages := s3.NewListObjectsV2Paginator(b.client, &s3.ListObjectsV2Input{Bucket: aws.String(bucket), Prefix: aws.String("users/")})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return errStorage
		}
		for _, obj := range page.Contents {
			key := aws.ToString(obj.Key)
			if !strings.HasPrefix(key, "users/") || obj.LastModified == nil || now.Sub(*obj.LastModified) < 24*time.Hour {
				continue
			}
			_, err = pool.Exec(ctx, `INSERT INTO object_deletions(object_key,upload_id,next_attempt_at,expires_at)
 SELECT $1,gen_random_uuid(),now(),now() WHERE NOT EXISTS
 (SELECT FROM letter_photos WHERE object_key=$1 OR thumb_object_key=$1)
 ON CONFLICT DO NOTHING`, key)
			if err != nil {
				return errStorage
			}
		}
	}
	return nil
}

func (b Bucket) Maintain(ctx context.Context, pool *pgxpool.Pool, clock func() time.Time) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	var next time.Time
	for {
		now := clock()
		if !now.Before(next) && b.Reconcile(ctx, pool, now) == nil {
			next = now.Add(24 * time.Hour)
		}
		for range 50 {
			more, err := b.CleanOne(ctx, pool)
			if err != nil || !more {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
