package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/persona"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/jackc/pgx/v5"
)

func TestConcurrentEvents(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())"); err != nil {
		t.Fatal(err)
	}
	c := Catalog{"1": "one", "2": "two", "3": "three", "4": "four"}
	done := make(chan error, 4)
	for _, works := range [][]string{{"1", "1", "2", "3"}, {"3", "4"}, {"1", "unknown"}, {"4"}} {
		go func() {
			done <- pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return c.Recommend(ctx, tx, "a", works, at) })
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	for range 4 {
		go func() {
			done <- pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return Settle(ctx, tx, "a", at.Add(96*time.Hour)) })
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if err := pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		for days, want := range []int{3, 4, 5, 6, 6} {
			events, err := Snapshot(ctx, tx, "a", at.Add(time.Duration(days)*24*time.Hour))
			if err != nil {
				return err
			}
			if len(events) != want {
				t.Errorf("day %d got %d", days, len(events))
			}
			for _, e := range events {
				if c[e.Work] == "" {
					t.Error("noncatalog event")
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestActivityAndFence(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())"); err != nil {
		t.Fatal(err)
	}
	ids := Population{"a"}
	w := Worker{Pool: p, Clock: func() time.Time { return at }}
	w.Roster[0].PersonaID = "a"
	w.Roster[0].PhotoCatalog = []persona.Photo{{EpisodeTags: []string{"walk"}}}
	w.Roster[0].Profile.TimeZone = "Asia/Tokyo"
	if !errors.Is(w.Tick(ctx, 0, "manual"), ErrUnavailable) {
		t.Fatal("before login")
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	at = at.Add(336 * time.Hour)
	if !errors.Is(w.Tick(ctx, 0, "manual"), ErrUnavailable) {
		t.Fatal("idle")
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := p.QueryRow(ctx, "SELECT pending_catchup FROM persona_world_state").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}

type localOnly struct {
	dest      *url.URL
	transport http.RoundTripper
}

func (l localOnly) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.URL.Scheme, req.URL.Host, req.Host = l.dest.Scheme, l.dest.Host, l.dest.Host
	return l.transport.RoundTrip(req)
}

func TestPublication(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())"); err != nil {
		t.Fatal(err)
	}
	if err := (Population{"a"}).Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	started := make(chan int32, 2)
	resume := make(chan struct{})
	defer func() {
		select {
		case <-resume:
		default:
			close(resume)
		}
	}()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		status, tag := "산책", "walk"
		n := calls.Add(1)
		if n == 4 || n == 5 {
			started <- n
			select {
			case <-resume:
			case <-ctx.Done():
				return
			}
		}
		switch n {
		case 2:
			tag = "other"
		case 3:
			status = strings.Repeat("가", 26)
		}
		text, _ := json.Marshal(map[string]any{"current_status": status, "active_goal_note": "목표", "daily_anchors": map[string]string{"meal_note": "밥", "commute_note": "버스", "small_detail": "꽃"}, "episode_summary": strings.Repeat("가", 150), "photo_tag": tag})
		_, _ = fmt.Fprintf(w, `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":%q}]}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"totalTokenCount":50,"serviceTier":"flex"}}`, text)
	}))
	defer srv.Close()
	defer func() {
		select {
		case <-resume:
		default:
			close(resume)
		}
	}()
	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localOnly{dest, srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()
	l := billing.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 1000000}}}
	w := Worker{Pool: p, Clock: func() time.Time { return at }, Model: "gemini-test", Client: gemini.New(l, "synthetic")}
	w.Roster[0].PersonaID = "a"
	w.Roster[0].PhotoCatalog = []persona.Photo{{EpisodeTags: []string{"walk"}}}
	w.Roster[0].Profile.TimeZone = "Asia/Tokyo"
	if err = w.Tick(ctx, 0, "manual"); !errors.Is(err, budget.ErrLimit) || calls.Load() != 0 {
		t.Fatal(err)
	}
	if _, err = p.Exec(ctx, "UPDATE persona_world_state SET next_tick_at=$1,pending_catchup=false", at.Add(-96*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err = l.Configure(ctx, 90000, []string{w.Model}, false); err != nil {
		t.Fatal(err)
	}
	if err = w.Tick(ctx, 0, "manual"); err != nil {
		t.Fatal(err)
	}
	if err = w.Tick(ctx, 0, "manual"); err != nil {
		t.Fatal(err)
	}
	var tagged bool
	if err = p.QueryRow(ctx, `SELECT count(*)=2 AND count(*) FILTER(WHERE trigger_meta->>'catchup'='true')=1 FROM ai_budget_ledger WHERE trigger_reason='world_tick_manual' AND involved_user_id IS NULL`).Scan(&tagged); err != nil || !tagged {
		t.Fatal("manual catchup audit", err)
	}
	if err = p.QueryRow(ctx, "SELECT count(*)=2 AND count(photo_tag)=1 AND max(photo_tag)='walk' FROM persona_episodes").Scan(&tagged); err != nil || !tagged {
		t.Fatal(err)
	}
	if err = w.Tick(ctx, 0, "manual"); err == nil {
		t.Fatal("expected failure")
	}
	if err = w.Tick(ctx, 0, "manual"); !errors.Is(err, ErrUnavailable) || calls.Load() != 3 {
		t.Fatal(err)
	}
	var ok bool
	if err = p.QueryRow(ctx, "SELECT version=2 AND current_status='산책' AND status='retrying' AND attempt_count=1 AND next_attempt_at=$1 FROM persona_world_state", at.Add(10*time.Minute)).Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
	at = at.Add(10 * time.Minute)
	done := make(chan error, 1)
	start := func() {
		go func() { done <- w.Tick(ctx, 0, "manual") }()
		select {
		case <-started:
		case e := <-done:
			t.Fatal("missing request", e)
		case <-time.After(5 * time.Second):
			t.Fatal("timeout")
		}
	}
	start()
	if err = pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return (Catalog{"a": "book"}).Recommend(ctx, tx, "a", []string{"a"}, at) }); err != nil {
		t.Fatal(err)
	}
	resume <- struct{}{}
	if err = <-done; err == nil {
		t.Fatal("stale event snapshot")
	}
	if err = p.QueryRow(ctx, "SELECT version=3 AND status='retrying' AND last_error_code='E_WORLD_CONFLICT' FROM persona_world_state").Scan(&ok); err != nil || !ok {
		t.Fatal("version conflict", err)
	}
	at = at.Add(30 * time.Minute)
	start()
	newer := w
	newer.Clock = func() time.Time { return at.Add(4 * time.Minute) }
	if err = newer.Tick(ctx, 0, "manual"); err != nil {
		t.Fatal(err)
	}
	resume <- struct{}{}
	if err = <-done; err == nil {
		t.Fatal("stale worker")
	}
	if err = p.QueryRow(ctx, "SELECT version=4 AND status='ok' AND (SELECT count(*)=3 FROM persona_episodes) FROM persona_world_state").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}

}
