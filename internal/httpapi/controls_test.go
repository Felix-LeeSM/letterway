package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/jackc/pgx/v5"
)

func TestControls(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO notifications(id,user_id,kind) VALUES(1,1,'delayed'),(2,1,'delivered')`); err != nil {
		t.Fatal(err)
	}
	tokens := []string{"", base64.RawURLEncoding.EncodeToString(make([]byte, 32)), base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))}
	for _, id := range []int{1, 2} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(tokens[id]), id); err != nil {
			t.Fatal(err)
		}
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: billing.Ledger{Pool: p}}
	mux := http.NewServeMux()
	c := Controls{API: a}
	c.Ledger.Pool = p
	c.Worker.World.Roster[0] = persona.Sheet{PersonaID: "a", Profile: persona.Profile{TimeZone: "Asia/Tokyo", ReplyTempo: "hours_to_day", ScheduleProfile: "weekday_office"}}
	c.Worker.World.Clock = func() time.Time { return time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC) }
	c.Register(mux)
	call := func(user int, origin, method, path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequestWithContext(ctx, method, "/api/admin/"+path, strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("Cookie", sessionCookie+"="+tokens[user])
		w := httptest.NewRecorder()
		Protect(mux).ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(path, w.Code)
		}
		return w.Body.String()
	}
	call(1, auth.Origin, "POST", "invites", "", 401)
	call(2, "https://example.invalid", "POST", "invites", "", 403)
	for _, kind := range []string{"invites", "recovery-codes"} {
		var out struct{ Code string }
		data := call(2, auth.Origin, "POST", kind, `{"user":"1"}`, 200)
		if json.Unmarshal([]byte(data), &out) != nil || !auth.Valid(out.Code) {
			t.Fatal("invalid code")
		}
		u, err := c.Accounts.Preview(ctx, auth.Digest(out.Code))
		if err != nil || (u.ID == 1) != (kind == "recovery-codes") {
			t.Fatal("digest")
		}
	}
	if _, err := p.Exec(ctx, `INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now());
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO reply_jobs(id,thread_id,status,scheduled_write_at,deliver_at) VALUES(10,1,'failed_hold',now(),now());
INSERT INTO letters(thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(1,1,'user','[]','next',now(),now())`); err != nil {
		t.Fatal(err)
	}
	call(2, auth.Origin, "PATCH", "settings", `{"paused":false,"models":["x"],"limit":1}`, 400)
	call(2, auth.Origin, "PATCH", "settings", `{"paused":true,"models":[],"limit":10}`, 204)
	call(2, auth.Origin, "PATCH", "world/a/pause", `{"paused":true}`, 204)
	call(2, auth.Origin, "POST", "world/a/tick", "", 409)
	l := billing.Ledger{Pool: p, Rates: budget.Rates{"synthetic": {Input: 1000000, Output: 1000000}}}
	if _, err := p.Exec(ctx, `INSERT INTO ai_budget_ledger(purpose,trigger_reason,involved_user_id,thread_id,persona_id,ref_id,attempt_no,model,tier,reserved_micros,settled_micros,status)
 SELECT 'reply','user_letter_reply_retry',1,1,'a',10,n,'synthetic','flex',10,10,'settled' FROM generate_series(1,5) n`); err != nil {
		t.Fatal(err)
	}
	call(2, auth.Origin, "POST", "reply-jobs/10/retry", "", 204)
	if err := l.Configure(ctx, 100000, []string{"synthetic"}, false); err != nil {
		t.Fatal(err)
	}
	id, err := l.Reserve(ctx, billing.Call{Model: "synthetic", Ref: 10, Thread: 1, User: 1, Persona: "a", Attempt: 1, Reason: "user_letter_reply"})
	if err != nil {
		t.Fatal(err)
	}
	var retry bool
	if err = p.QueryRow(ctx, "SELECT attempt_no=6 AND trigger_reason='user_letter_reply_retry' FROM ai_budget_ledger WHERE call_id=$1", id).Scan(&retry); err != nil || !retry {
		t.Error("retry audit", err)
	}
	call(2, auth.Origin, "PATCH", "settings", `{"paused":true,"models":[],"limit":10}`, 204)
	call(2, auth.Origin, "POST", "reply-jobs/10/abandon", "", 409)
	if _, err := p.Exec(ctx, "UPDATE reply_jobs SET status='budget_hold' WHERE id=10"); err != nil {
		t.Fatal(err)
	}
	l.Reevaluate = func(ctx context.Context, tx pgx.Tx, rates budget.Rates, free int64) error {
		return mail.ResumeBudgetHolds(ctx, tx, rates, free, func(context.Context, pgx.Tx, int64) (string, int, error) { return "", 0, pgx.ErrNoRows })
	}
	if err = l.Configure(ctx, 100000, []string{"synthetic"}, false); err == nil {
		t.Fatal("resume should fail")
	}
	call(2, auth.Origin, "POST", "reply-jobs/10/abandon", "", 204)
	var ok bool
	if err := p.QueryRow(ctx, `SELECT (SELECT status='paused' FROM persona_world_state) AND (SELECT monthly_limit_micros=10 AND ai_calls_paused FROM app_settings) AND EXISTS(SELECT FROM reply_jobs j JOIN reply_job_inputs i ON i.job_id=j.id WHERE j.status='queued' AND j.id<>10)`).Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}
