package httpapi

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func TestSavedNotes(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(1,1,1,'user','[["first","private sentence"]]','',now(),now());
INSERT INTO letter_notes(thread_id,letter_id,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
VALUES(1,1,'correction',1,1,'private','fix','note',now()),(1,1,'correction',1,1,'future','fix','note',now()+interval '1 day')`); err != nil {
		t.Fatal(err)
	}
	tokens := []string{"", base64.RawURLEncoding.EncodeToString(make([]byte, 32)), base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))}
	for _, id := range []int{1, 2} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(tokens[id]), id); err != nil {
			t.Fatal(err)
		}
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}}
	mux := http.NewServeMux()
	a.RegisterNotes(mux, map[string]string{"a": "ja"})
	call := func(user int, method, path string, code int) string {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "/api/notes"+path, nil)
		req.Header.Set("Origin", auth.Origin)
		req.Header.Set("Cookie", sessionCookie+"="+tokens[user])
		res := httptest.NewRecorder()
		Protect(mux).ServeHTTP(res, req)
		if res.Code != code {
			t.Fatal(method, path, res.Code)
		}
		return res.Body.String()
	}
	call(1, "GET", "/2", 404)
	call(2, "GET", "/1", 404)
	call(2, "PUT", "/1", 404)
	call(1, "PUT", "/1", 204)
	call(1, "PUT", "/1", 404)
	savedBody := call(1, "GET", "", 200)
	if strings.Count(savedBody, "private") != 2 || !strings.Contains(savedBody, `"context":"first private sentence"`) || !strings.Contains(savedBody, `"language":"ja"`) || strings.TrimSpace(call(2, "GET", "", 200)) != "[]" {
		t.Fatalf("owner scope, context, or language: %s", savedBody)
	}
	singleBody := call(1, "GET", "/1", 200)
	if !strings.Contains(singleBody, `"context":"first private sentence"`) || !strings.Contains(singleBody, `"language":"ja"`) {
		t.Fatalf("single note missing context or language: %s", singleBody)
	}
	call(2, "DELETE", "/1", 404)
	call(1, "DELETE", "/1", 204)
}
