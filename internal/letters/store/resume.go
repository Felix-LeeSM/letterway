package store

import (
	"context"
	"errors"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/jackc/pgx/v5"
)

type InputSelector func(context.Context, pgx.Tx, int64) (string, int, error)

// ResumeBudgetHolds executes under the caller's app_settings FOR UPDATE transaction.
func ResumeBudgetHolds(ctx context.Context, tx pgx.Tx, rates budget.Rates, free int64, selectInput InputSelector) error {
	rows, err := tx.Query(ctx, "SELECT id FROM reply_jobs WHERE status='budget_hold' ORDER BY scheduled_write_at,id FOR UPDATE")
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	var waiting []budget.Waiting
	for _, id := range ids {
		model, photos, err := selectInput(ctx, tx, id)
		if errors.Is(err, letters.ErrOverflow) {
			if _, err = tx.Exec(ctx, "UPDATE reply_jobs SET status='failed_hold',last_error_code=$2 WHERE id=$1", id, string(letters.ErrCodeContextOverflow)); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		waiting = append(waiting, budget.Waiting{ID: id, Model: model, Photos: photos, Status: "budget_hold"})
	}
	ready := rates.Resume(free, waiting)
	_, err = tx.Exec(ctx, "UPDATE reply_jobs SET status='queued',next_attempt_at=now() WHERE id=ANY($1) AND status='budget_hold'", ready)
	return err
}

func (w Worker) ReevaluateBudgetHolds(ctx context.Context, tx pgx.Tx, rates budget.Rates, free int64) error {
	return ResumeBudgetHolds(ctx, tx, rates, free, w.SelectInput)
}
