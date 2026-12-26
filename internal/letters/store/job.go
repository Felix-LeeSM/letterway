package store

import (
	"context"
	"errors"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Job struct {
	ID, Thread, User, Generation int64
	Persona                      string
	Attempt                      int
	Written                      time.Time
}

var ErrLost = errors.New("reply lease unavailable")

func Claim(ctx context.Context, p *pgxpool.Pool, now time.Time) (Job, error) {
	var j Job
	err := p.QueryRow(ctx, `WITH candidate AS (
SELECT id FROM reply_jobs WHERE (status='queued' AND scheduled_write_at<=$1 AND next_attempt_at<=$1) OR (status='generating' AND lease_until<=$1 AND draft_payload IS NULL)
ORDER BY scheduled_write_at,id LIMIT 1 FOR UPDATE SKIP LOCKED)
UPDATE reply_jobs j SET status='generating',lease_until=$1::timestamptz+interval '3 minutes',lease_generation=lease_generation+1,actual_written_at=$1
FROM candidate c,threads t WHERE c.id=j.id AND t.id=j.thread_id
RETURNING j.id,j.thread_id,t.user_id,t.persona_id,j.lease_generation,j.attempt_count,j.actual_written_at`, now).Scan(&j.ID, &j.Thread, &j.User, &j.Persona, &j.Generation, &j.Attempt, &j.Written)
	return j, err
}

func (j Job) lock(ctx context.Context, tx pgx.Tx) error {
	var id int64
	if err := tx.QueryRow(ctx, `SELECT id FROM reply_jobs WHERE id=$1 AND status='generating' AND lease_generation=$2 AND lease_until>clock_timestamp() FOR UPDATE`, j.ID, j.Generation).Scan(&id); err != nil {
		return ErrLost
	}
	return nil
}

func (j Job) Read(ctx context.Context, tx pgx.Tx, ids []int64) error {
	if err := j.lock(ctx, tx); err != nil {
		return err
	}
	if len(ids) == 0 {
		return letters.ErrOverflow
	}
	tag, err := tx.Exec(ctx, `UPDATE letters l SET read_at=coalesce(read_at,$3) FROM reply_job_inputs i WHERE i.job_id=$1 AND l.id=i.letter_id AND l.id=ANY($2)`, j.ID, ids, j.Written)
	if err != nil || tag.RowsAffected() != int64(len(ids)) {
		return ErrLost
	}
	_, err = tx.Exec(ctx, `DELETE FROM reply_job_inputs i USING letters l WHERE job_id=$1 AND l.id=i.letter_id AND NOT(l.id=ANY($2)) AND l.read_at IS NULL`, j.ID, ids)
	if err != nil {
		return err
	}
	var count int
	if err = tx.QueryRow(ctx, "SELECT count(*) FROM reply_job_inputs WHERE job_id=$1", j.ID).Scan(&count); err != nil || count != len(ids) {
		return ErrLost
	}
	return nil
}

func (j Job) Fail(ctx context.Context, p *pgxpool.Pool, cause error) error {
	return pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		kind := letters.FailureGeneration
		switch {
		case errors.Is(cause, budget.ErrLimit):
			if _, err := tx.Exec(ctx, "SELECT singleton FROM app_settings FOR UPDATE"); err != nil {
				return err
			}
			kind = letters.FailureBudget
		case errors.Is(cause, letters.ErrOverflow):
			kind = letters.FailureOverflow
		}
		decision := letters.DecideFailure(j.Attempt, kind)
		code := string(decision.ErrorCode)
		if kind == letters.FailureBudget {
			code = string(budget.ErrCodeBudget)
		}
		if err := j.lock(ctx, tx); err != nil {
			return err
		}
		if decision.Notify {
			if _, err := tx.Exec(ctx, `INSERT INTO notifications(user_id,thread_id,kind,reply_job_id) VALUES($1,$2,'delayed',$3) ON CONFLICT(reply_job_id,kind) DO NOTHING`, j.User, j.Thread, j.ID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE reply_jobs SET status=$3,last_error_code=$4,lease_until=NULL,attempt_count=$5,next_attempt_at=now()+make_interval(mins=>$6) WHERE id=$1 AND lease_generation=$2 AND status='generating'`, j.ID, j.Generation, decision.Status, code, decision.Attempt, decision.DelayMinutes)
		return err
	})
}
