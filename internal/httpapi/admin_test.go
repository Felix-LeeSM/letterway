package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
)

func TestAuditScope(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO user_profiles(user_id,display_name,handle,bio,japanese_level,english_level) VALUES(1,'test','test','SECRET',1,1);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(1,1,1,'user','[["SECRET"]]','SECRET',now(),now());
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at,draft_payload) VALUES(1,1,now(),now(),'"SECRET"');
INSERT INTO persona_world_state(persona_id,local_date,daily_anchors,next_tick_at) VALUES('a',current_date,'{"meal_note":"카레","commute_note":"자전거","small_detail":"노을"}',now()),('b',current_date,'[]',now());
INSERT INTO persona_events(persona_id,occurred_at,kind,work_id,reaction_id,prompted_by_recommendation) VALUES('a',now(),'watched','work-1','SECRET_REACTION',true);
INSERT INTO ai_budget_ledger(purpose,trigger_reason,trigger_meta,persona_id,ref_id,attempt_no,model,tier,reserved_micros)
VALUES('world_tick','world_tick_manual','{"private":"SECRET"}','a',1,1,'test','flex',12)`); err != nil {
		t.Fatal(err)
	}
	var roster [16]persona.Sheet
	roster[0] = persona.Sheet{
		PersonaID: "a",
		Profile: persona.Profile{
			DisplayName:     persona.NaturalText{Text: "はるか"},
			CurrentCity:     persona.NaturalText{Text: "도쿄"},
			Country:         persona.NaturalText{Text: "일본"},
			PrimaryLanguage: "ja",
			TimeZone:        "Asia/Tokyo",
		},
		Base: persona.Biography{
			EducationAndWork: persona.NaturalText{Text: "사진 현상소"},
		},
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: billing.Ledger{Pool: p}}
	mux := http.NewServeMux()
	a.RegisterAudit(mux, roster, false)
	muxEnabled := http.NewServeMux()
	a.RegisterAudit(muxEnabled, roster, true)
	for _, id := range []int{1, 2} {
		token := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{byte(id & 255)}, 32))
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(token), id); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"llm-calls", "world-status", "llm-calls?reason=world_tick_regular"} {
			req := httptest.NewRequestWithContext(ctx, "GET", "/api/admin/"+path, nil)
			req.Header.Set("Cookie", sessionCookie+"="+token)
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, req)
			body := res.Body.String()
			if id == 1 && res.Code != 401 || id == 2 && res.Code != 200 {
				t.Fatal(path, res.Code)
			}
			for _, forbidden := range []string{"SECRET", "SECRET_REACTION", "prompted_by_recommendation"} {
				if strings.Contains(body, forbidden) {
					t.Fatalf("%s leaked %s", path, forbidden)
				}
			}
			if id == 2 && (path == "llm-calls") != strings.Contains(body, "world_tick_manual") {
				t.Fatal("reason filter")
			}
			if id == 2 && path == "world-status" {
				for _, want := range []string{
					`"workerEnabled":false`,
					`"name":"はるか"`,
					`"city":"도쿄"`,
					`"country":"일본"`,
					`"language":"ja"`,
					`"job":"사진 현상소"`,
					`"zone":"Asia/Tokyo"`,
					`"meal":"카레"`,
					`"commute":"자전거"`,
					`"detail":"노을"`,
					`"workId":"work-1"`,
					`"kind":"watched"`,
				} {
					if !strings.Contains(body, want) {
						t.Fatalf("world-status missing %s in %s", want, body)
					}
				}
			}
		}
		if id == 2 {
			req := httptest.NewRequestWithContext(ctx, "GET", "/api/admin/world-status", nil)
			req.Header.Set("Cookie", sessionCookie+"="+token)
			res := httptest.NewRecorder()
			muxEnabled.ServeHTTP(res, req)
			if res.Code != 200 || !strings.Contains(res.Body.String(), `"workerEnabled":true`) {
				t.Fatalf("workerEnabled=true missing: %d %s", res.Code, res.Body.String())
			}
		}
	}
}

func TestAuditRetriedReplyCountsUniqueInputs(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(2,true);
INSERT INTO threads(id,user_id,persona_id) VALUES(10,2,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(100,10,1,'user','[["hi"]]','hi',now(),now());
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at,status) VALUES(20,10,now(),now(),'scheduled');
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(20,10,100);
INSERT INTO ai_budget_ledger(purpose,trigger_reason,involved_user_id,thread_id,persona_id,ref_id,attempt_no,model,tier,reserved_micros)
VALUES('reply','user_letter_reply',2,10,'a',20,1,'test','flex',12),
      ('reply','user_letter_reply_retry',2,10,'a',20,2,'test','flex',12)`); err != nil {
		t.Fatal(err)
	}
	token := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,2,now(),now()+interval '1 hour')", auth.Digest(token)); err != nil {
		t.Fatal(err)
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: billing.Ledger{Pool: p}}
	mux := http.NewServeMux()
	a.RegisterAudit(mux, [16]persona.Sheet{}, false)
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/admin/llm-calls", nil)
	req.Header.Set("Cookie", sessionCookie+"="+token)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var rows []struct {
		Reason  string `json:"reason"`
		Letters int    `json:"letters"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	for _, row := range rows {
		if row.Letters != 1 {
			t.Fatalf("reason=%s letters=%d, want 1", row.Reason, row.Letters)
		}
	}
}
