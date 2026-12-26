package store

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/jackc/pgx/v5"
)

func TestFirstRead(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := p.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO users(id) VALUES(1);
INSERT INTO user_profiles(user_id,display_name,handle,japanese_level,english_level) VALUES(1,'test','test',1,1);
INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now());
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO relationship_state(thread_id,first_letter_at) VALUES(1,now());
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now());
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at) SELECT i,1,i,'user',jsonb_build_array(jsonb_build_array(repeat('あ',2000))),'abc',now() FROM generate_series(1,2)i;
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(1,1,1),(1,1,2);
INSERT INTO letter_photos(letter_id,source,object_key,width,height) SELECT i,'user_upload','hidden',1,1 FROM generate_series(1,2)i,generate_series(1,2)j;`)
	var now time.Time
	if err := p.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
		t.Fatal(err)
	}
	j, err := Claim(ctx, p, now)
	if err != nil {
		t.Fatal(err)
	}
	w := Worker{}
	w.World.Clock = func() time.Time { return now }
	w.World.Roster[0].PersonaID = "a"
	w.World.Model = "a"
	l := billing.Ledger{Pool: p, Rates: budget.Rates{"a": {Input: 1000000, Output: 1000000}}, Reevaluate: w.ReevaluateBudgetHolds}
	call := billing.Call{Model: "a", Ref: 1, Thread: 1, User: 1, Persona: "a", Photos: 2, Reason: "user_letter_reply", Attempt: 1}
	reserve := func() (string, error) {
		return l.ReserveWith(ctx, call, func(tx pgx.Tx) error { return j.Read(ctx, tx, []int64{1}) })
	}
	if _, err = reserve(); !errors.Is(err, budget.ErrLimit) {
		t.Fatal(err)
	}
	if err = j.Fail(ctx, p, err); err != nil {
		t.Fatal(err)
	}
	assert := func(query string) {
		t.Helper()
		var ok bool
		if e := p.QueryRow(ctx, query).Scan(&ok); e != nil || !ok {
			t.Fatal(query, e)
		}
	}
	assert("SELECT count(*)=2 AND count(read_at)=0 FROM letters JOIN reply_job_inputs ON id=letter_id")
	if err = l.Configure(ctx, 18144, []string{"a"}, false); err != nil {
		t.Fatal(err)
	}
	assert("SELECT status='queued' AND attempt_count=0 FROM reply_jobs")
	old := j
	j, err = Claim(ctx, p, now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(old.Fail(ctx, p, ErrLost), ErrLost) {
		t.Fatal("stale generation")
	}
	id, err := reserve()
	if err != nil {
		t.Fatal(err)
	}
	if err = l.Settle(ctx, id, nil, ""); err != nil {
		t.Fatal(err)
	}
	if err = j.Fail(ctx, p, ErrLost); err != nil {
		t.Fatal(err)
	}
	assert("SELECT count(*)=1 AND count(read_at)=1 FROM letters JOIN reply_job_inputs ON id=letter_id")
	assert("SELECT read_at IS NULL FROM letters WHERE id=2")
	assert("SELECT attempt_count=1 AND status='queued' AND next_attempt_at>now()+interval '4 minutes' FROM reply_jobs")
}

type localModel struct {
	dest *url.URL
	http.RoundTripper
}

func (l localModel) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.URL.Scheme, req.URL.Host, req.Host = l.dest.Scheme, l.dest.Host, l.dest.Host
	return l.RoundTripper.RoundTrip(req)
}

func TestReplyWorker(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := p.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO users(id) VALUES(1);
INSERT INTO user_profiles(user_id,display_name,handle,japanese_level,english_level) VALUES(1,'test','test',1,1);
INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now());
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO relationship_state(thread_id,first_letter_at) VALUES(1,now());
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now());
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at) VALUES(1,1,1,'user','[["Hi."]]','Hi.',now());
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(1,1,1);`)
	exec(`UPDATE reply_jobs SET deliver_at=now()+interval '1 day' WHERE id=1;
UPDATE letters SET seq=20 WHERE id=1;
INSERT INTO reply_jobs(id,thread_id,status,scheduled_write_at,deliver_at) SELECT i,1,'delivered',now(),now() FROM generate_series(2,10)i;
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) SELECT i,1,i,'user',jsonb_build_array(jsonb_build_array('past_input_'||i)),'past',now(),now() FROM generate_series(2,10)i;
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) SELECT i,1,i FROM generate_series(2,10)i;
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at,reply_job_id) SELECT 100+i,1,100+i,'persona',jsonb_build_array(jsonb_build_array('past_reply_'||i)),'past',now(),now(),i FROM generate_series(2,10)i;
INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary) VALUES('a',1,current_date-1,'routine','public_past'),('a',2,current_date+1,'routine','public_future');
INSERT INTO relationship_shared_moments(thread_id,summary) VALUES(1,'recent_memory');
INSERT INTO relationship_shared_moments(thread_id,summary,cooldown_until_reply_seq) SELECT 1,'hidden_memory',10 FROM generate_series(1,9);
UPDATE letters SET paragraphs='[["old city"]]' WHERE id=8;
INSERT INTO relationship_facts(user_id,persona_id,thread_id,fact_key,value,source_letter_seq,source_letter_id) VALUES(1,'a',1,'city','corrected city',9,9);`)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, e := io.ReadAll(req.Body)
		text := string(raw)
		if strings.Contains(text, "world_tick") || strings.Contains(text, "current_status") {
			if strings.Contains(text, "past_reply_10") {
				t.Error("private history in world")
			}
			select {
			case <-req.Context().Done():
			case <-time.After(4 * time.Second):
			}
			return
		}
		if e != nil || !strings.Contains(text, "past_reply_10") || !strings.Contains(text, "past_input_3") || strings.Contains(text, "past_reply_2") || !strings.Contains(text, "public_past") || strings.Contains(text, "public_future") || !strings.Contains(text, "recent_memory") || strings.Contains(text, "hidden_memory") || !strings.Contains(text, "old city") || !strings.Contains(text, "corrected city") || !strings.Contains(text, "Facts override conflicting history") || !strings.Contains(text, "Tone stage 1") {
			t.Error("incorrect history")
		}
		if calls.Add(1) <= 5 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprintf(w, `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":%q}]}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"totalTokenCount":50,"serviceTier":"flex"}}`, `{"reply_paragraphs":[["Good morning."]],"recommended_work_ids":["book","book"],"memory_patch":{"add_shared_moments":[{"summary":"extra_memory"}]}}`)
	}))
	defer srv.Close()
	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localModel{dest, srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()
	var at time.Time
	if err = p.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&at); err != nil {
		t.Fatal(err)
	}
	l := billing.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 1000000}}}
	if err = l.Configure(ctx, 100000, []string{"gemini-test"}, false); err != nil {
		t.Fatal(err)
	}
	w := Worker{World: public.Worker{Pool: p, Clock: func() time.Time { return at }, Model: "gemini-test", Client: gemini.New(l, "synthetic")}, Catalog: public.Catalog{"book": "Book"}}
	w.World.Roster[0].PersonaID = "a"
	w.World.Roster[0].Profile.PrimaryLanguage = "en"
	for n := 1; n <= 5; n++ {
		if err = w.Once(ctx); !errors.Is(err, gemini.ErrTemporary) {
			t.Fatal(n, err)
		}
		if n < 5 {
			exec("UPDATE reply_jobs SET next_attempt_at=now()-interval '1 second'")
		}
		at = at.Add(time.Second)
	}
	assert := func(sql string) {
		t.Helper()
		var ok bool
		if e := p.QueryRow(ctx, sql).Scan(&ok); e != nil || !ok {
			t.Fatal(sql, e)
		}
	}
	assert("SELECT status='failed_hold' AND attempt_count=5 FROM reply_jobs WHERE id=1")
	exec("UPDATE reply_jobs SET next_attempt_at=now()-interval '1 second',status='queued',attempt_count=0 WHERE id=1")
	exec("UPDATE app_settings SET world_scheduler_state='active',last_user_active_at=now(); UPDATE persona_world_state SET pending_catchup=true")
	w.CatchupTimeout = 800 * time.Millisecond
	if err = w.Once(ctx); err != nil {
		t.Fatal(err)
	}
	assert("SELECT status='scheduled' AND draft_payload IS NOT NULL AND draft_payload::text NOT LIKE '%extra_memory%' AND deliver_at>now()+interval '23 hours' FROM reply_jobs WHERE id=1")
	assert("SELECT count(*)=1 FROM persona_schedules")
	assert("SELECT status='retrying' AND attempt_count=1 AND lease_until IS NULL AND next_attempt_at>now() FROM persona_world_state")
	assert("SELECT count(*)=7 AND count(*) FILTER(WHERE status='failed')=6 AND count(*) FILTER(WHERE status='settled' AND settled_micros IS NOT NULL)=1 AND count(*) FILTER(WHERE error_code='E_GENERATION')=5 AND count(*) FILTER(WHERE error_code='E_TIMEOUT')=1 FROM ai_budget_ledger")
	assert("SELECT count(*)=1 AND max(read_at)<(SELECT actual_written_at FROM reply_jobs WHERE id=1) FROM letters WHERE id=1")
}
