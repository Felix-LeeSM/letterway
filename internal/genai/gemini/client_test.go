package gemini

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/jackc/pgx/v5"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
)

func TestWire(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("x-goog-api-key") != "AQ.synthetic-key_1" {
			t.Error("unexpected authentication header")
		}
		var body struct {
			ServiceTier      string
			GenerationConfig struct {
				MaxOutputTokens int
				ThinkingConfig  struct{ ThinkingBudget int }
			}
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.ServiceTier != "flex" || body.GenerationConfig.MaxOutputTokens != 2048 || body.GenerationConfig.ThinkingConfig.ThinkingBudget != 64 {
			t.Error("missing limits")
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"thoughtsTokenCount":6,"totalTokenCount":56,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	l := store.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 2000000, Thinking: 3000000, Cap: 64}}}
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'); INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}
	if err := l.Configure(ctx, 90000, []string{"gemini-test"}, false); err != nil {
		t.Fatal(err)
	}
	c := New(l, "bad\nkey")
	c.endpoint = srv.URL + "/"
	r := Request{Text: "synthetic", Call: store.Call{Model: "gemini-test", Ref: 1, User: 1, Persona: "a", Thread: 1, Reason: "user_letter_reply", Attempt: 1}}
	if _, err := c.Generate(ctx, r); !errors.Is(err, ErrConfig) {
		t.Fatal("bad key accepted", err)
	}
	c.key = "AQ.synthetic-key_1"
	data, err := c.Generate(ctx, r)
	if err != nil || string(data) != "{}" {
		t.Fatal(err)
	}
	for _, bad := range []Request{
		{Text: strings.Repeat("x", 12001), Call: r.Call},
		{Text: strings.Repeat("x", 4001), Call: store.Call{World: true, Model: "gemini-test"}},
		{Text: "test", Call: store.Call{Model: "unknown"}},
		{Text: "test", Call: r.Call, Images: [][]byte{{1}}},
	} {
		if _, err := c.Generate(ctx, bad); err == nil {
			t.Fatal("invalid request")
		}
	}
	var amount int64
	if err := p.QueryRow(ctx, "SELECT sum(settled_micros)::bigint FROM ai_budget_ledger HAVING count(*)=1").Scan(&amount); err != nil || amount != 76 || calls.Load() != 1 {
		t.Fatal(amount, err)
	}
}

func TestReservationGate(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		http.Error(w, "private", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	l := store.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 1000000}}}
	c := New(l, "synthetic")
	c.endpoint = srv.URL + "/"
	r := Request{Text: "private", Call: store.Call{World: true, Model: "gemini-test", Ref: 1, Attempt: 1, Persona: "synthetic", Reason: "world_tick_regular"}}
	for _, paused := range []bool{true, false} {
		models := []string{}
		if paused {
			models = append(models, r.Call.Model)
		}
		if err := l.Configure(ctx, 50000, models, paused); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Generate(ctx, r); !errors.Is(err, budget.ErrLimit) {
			t.Fatal(err)
		}
	}
	if err := l.Configure(ctx, 50000, []string{r.Call.Model}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GenerateWith(ctx, r, func(pgx.Tx) error { return ErrConfig }); !errors.Is(err, ErrConfig) || calls.Load() != 0 {
		t.Fatal(err)
	}
	if _, err := c.Generate(ctx, r); !errors.Is(err, ErrTemporary) || calls.Load() != 1 {
		t.Fatal(err)
	}
	var failedOK bool
	if err := p.QueryRow(ctx, "SELECT status='failed' AND error_code='E_WORLD' AND settled_micros IS NULL AND COALESCE(settled_micros,reserved_micros)=4800 FROM ai_budget_ledger").Scan(&failedOK); err != nil || !failedOK {
		t.Fatalf("expected failed world ledger entry with conservative reservation: %v %v", failedOK, err)
	}
}

func TestHeliumThinkingLevelWire(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var step atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ServiceTier      string
			GenerationConfig struct {
				MaxOutputTokens int
				ThinkingConfig  map[string]any
			}
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil ||
			body.ServiceTier != "flex" ||
			body.GenerationConfig.MaxOutputTokens != 4096 ||
			body.GenerationConfig.ThinkingConfig["thinkingLevel"] != "low" {
			t.Errorf("unexpected helium payload: %+v", body)
		}
		if _, hasBudget := body.GenerationConfig.ThinkingConfig["thinkingBudget"]; hasBudget {
			t.Error("thinkingBudget must be omitted when thinkingLevel is set")
		}
		if step.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":14048,"candidatesTokenCount":1500,"thoughtsTokenCount":2400,"totalTokenCount":17948,"serviceTier":"flex"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":1000,"candidatesTokenCount":2000,"thoughtsTokenCount":2097,"totalTokenCount":5097,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	l := store.Ledger{Pool: p, Rates: budget.Rates{"gemini-helium": {Input: 750000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "low"}}}
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'); INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}
	if err := l.Configure(ctx, 100000, []string{"gemini-helium"}, false); err != nil {
		t.Fatal(err)
	}
	c := New(l, "synthetic")
	c.endpoint = srv.URL + "/"
	req := Request{Text: "synthetic", Images: [][]byte{{1}}, Call: store.Call{Photos: 1, Model: "gemini-helium", Ref: 1, User: 1, Persona: "a", Thread: 1, Reason: "user_letter_reply", Attempt: 1}}
	data, err := c.Generate(ctx, req)
	if err != nil || string(data) != "{}" {
		t.Fatalf("valid combined output+thinking rejected: %s %v", data, err)
	}
	var settled int64
	if err := p.QueryRow(ctx, "SELECT settled_micros FROM ai_budget_ledger LIMIT 1").Scan(&settled); err != nil || settled != 25161 {
		t.Fatalf("unexpected settled cost: %d %v", settled, err)
	}
	req.Call.Attempt = 2
	if _, err := c.Generate(ctx, req); !errors.Is(err, ErrResponse) {
		t.Fatalf("expected ErrResponse on combined overflow, got %v", err)
	}
}
