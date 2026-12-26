package db

import (
	"context"
	"errors"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/jackc/pgx/v5"
)

func TestReservations(t *testing.T) {
	ctx := t.Context()
	p := database(t)
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `UPDATE app_settings SET ai_calls_paused=false,monthly_limit_micros=2724,allowed_models='{a}';
 INSERT INTO users(id) VALUES(1);
 INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
 INSERT INTO reply_jobs(id,thread_id,status,scheduled_write_at,deliver_at) VALUES(1,1,'budget_hold',now(),now())`)
	l := store.Ledger{Pool: p, Rates: budget.Rates{"a": {Input: 100000, Output: 100000, Thinking: 100000, Cap: 100}}}
	world := store.Call{World: true, Model: "a", Ref: 1, Persona: "a", Attempt: 1, Reason: "world_tick_manual"}
	type result struct {
		id  string
		err error
	}
	done := make(chan result, 4)
	start := make(chan struct{})
	for i := range cap(done) {
		go func() {
			<-start
			call := world
			call.Ref = int64(i + 1)
			id, err := l.Reserve(ctx, call)
			done <- result{id, err}
		}()
	}
	close(start)
	var winner string
	for range cap(done) {
		r := <-done
		if errors.Is(r.err, budget.ErrLimit) {
			continue
		}
		if r.err != nil || winner != "" {
			t.Fatal("reservation", r.err)
		}
		winner = r.id
	}
	if winner == "" {
		t.Fatal("no winner")
	}
	if err := l.Settle(ctx, winner, nil, ""); err != nil {
		t.Fatal(err)
	}
	if l.ReleaseUnsent(ctx, winner) == nil {
		t.Fatal("double accounting")
	}
	var ok bool
	if err := p.QueryRow(ctx, "SELECT settled_micros=490 AND involved_user_id IS NULL AND trigger_reason='world_tick_manual' FROM ai_budget_ledger").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
	execute(t, p, "UPDATE app_settings SET monthly_limit_micros=2315")
	if err := l.Resume(ctx, func(ctx context.Context, tx pgx.Tx, rates budget.Rates, free int64) error {
		return mail.ResumeBudgetHolds(ctx, tx, rates, free, func(context.Context, pgx.Tx, int64) (string, int, error) { return "a", 2, nil })
	}); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(ctx, "SELECT status='queued' FROM reply_jobs").Scan(&ok); err != nil || !ok {
		t.Fatal("hold", err)
	}
	reply := store.Call{Model: "a", Ref: 1, Thread: 1, User: 1, Persona: "a", Photos: 2, Reason: "user_letter_reply", Attempt: 1}
	id, err := l.Reserve(ctx, reply)
	if err != nil {
		t.Fatal(err)
	}
	if err = l.ReleaseUnsent(ctx, id); err != nil {
		t.Fatal(err)
	}
	execute(t, p, "UPDATE app_settings SET ai_calls_paused=true")
	if _, err = l.Reserve(ctx, reply); !errors.Is(err, budget.ErrLimit) {
		t.Fatal(err)
	}
}

func TestMeasuredRecovery(t *testing.T) {
	ctx := t.Context()
	p := database(t)
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO users(id) VALUES(1);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO reply_jobs(id,thread_id,status,scheduled_write_at,deliver_at) VALUES(1,1,'budget_hold',now(),now())`)
	l := store.Ledger{Pool: p, Rates: budget.Rates{"a": {Input: 1000000, Output: 2000000, Thinking: 3000000, Cap: 100}}, Reevaluate: func(ctx context.Context, tx pgx.Tx, rates budget.Rates, free int64) error {
		return mail.ResumeBudgetHolds(ctx, tx, rates, free, func(context.Context, pgx.Tx, int64) (string, int, error) {
			w, err := letters.Fit(letters.Window{Letters: 2}, false, func(w letters.Window) int { return w.Letters * 7000 })
			return "a", 2 * w.Letters, err
		})
	}}
	assert := func(query string) {
		t.Helper()
		var ok bool
		if err := p.QueryRow(ctx, query).Scan(&ok); err != nil || !ok {
			t.Fatal(query, err)
		}
	}
	const ready = "SELECT status='queued' FROM reply_jobs"
	const hold = "UPDATE reply_jobs SET status='budget_hold'"
	if err := l.Configure(ctx, 20492, []string{"a"}, false); err != nil {
		t.Fatal(err)
	}
	assert(ready)
	call := store.Call{Model: "a", Ref: 1, Thread: 1, User: 1, Persona: "a", Photos: 2, Reason: "user_letter_reply", Attempt: 1}
	reserve := func() string {
		t.Helper()
		id, err := l.Reserve(ctx, call)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	id := reserve()
	execute(t, p, hold)
	if err := l.ReleaseUnsent(ctx, id); err != nil {
		t.Fatal(err)
	}
	assert(ready)
	id = reserve()
	execute(t, p, hold)
	if err := l.Configure(ctx, 20515, []string{"a"}, false); err != nil {
		t.Fatal(err)
	}
	assert("SELECT status='budget_hold' FROM reply_jobs")
	if err := l.Settle(ctx, id, &budget.Usage{Input: 10, Output: 2, Thinking: 3}, ""); err != nil {
		t.Fatal(err)
	}
	assert("SELECT settled_micros=23 AND input_tokens=10 AND output_tokens=2 AND thinking_tokens=3 FROM ai_budget_ledger WHERE status='settled'")
	assert(ready)
	if err := l.Settle(ctx, reserve(), &budget.Usage{Input: 20493}, ""); err != nil {
		t.Fatal(err)
	}
	assert("SELECT ai_calls_paused FROM app_settings")
	assert("SELECT max(settled_micros)=20493 FROM ai_budget_ledger")
	execute(t, p, "UPDATE app_settings SET monthly_limit_micros=999999")
	if _, err := l.Reserve(ctx, call); !errors.Is(err, budget.ErrLimit) {
		t.Fatal(err)
	}
}
