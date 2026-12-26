package httpapi

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func TestNotifications(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO notifications(id,user_id,kind) VALUES(1,1,'delayed'),(2,1,'delivered'),(3,2,'delivered')`); err != nil {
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
	a.RegisterAlerts(mux)
	call := func(user int, method, path string, code int) string {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "/api/notifications"+path, nil)
		req.Header.Set("Origin", auth.Origin)
		req.Header.Set("Cookie", sessionCookie+"="+tokens[user])
		res := httptest.NewRecorder()
		Protect(mux).ServeHTTP(res, req)
		if res.Code != code {
			t.Fatal(method, path, res.Code)
		}
		return res.Body.String()
	}

	call(2, "PUT", "/1", 404)
	if strings.Contains(call(2, "GET", "", 200), "delayed") || !strings.Contains(call(1, "GET", "", 200), `"unread":2`) {
		t.Fatal("scope")
	}
	for range 2 {
		call(1, "PUT", "/1", 204)
		if !strings.Contains(call(1, "GET", "", 200), `"unread":1`) {
			t.Fatal("unread")
		}
	}
	var firstReadAt time.Time
	for i := range 2 {
		call(1, "PUT", "/read-all", 204)
		if !strings.Contains(call(1, "GET", "", 200), `"unread":0`) {
			t.Fatal("read-all did not clear unread")
		}
		var current time.Time
		if err := p.QueryRow(ctx, "SELECT read_at FROM notifications WHERE id=2").Scan(&current); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			firstReadAt = current
		} else if !current.Equal(firstReadAt) {
			t.Fatalf("read-all overwrote read_at: %v -> %v", firstReadAt, current)
		}
	}
	if !strings.Contains(call(2, "GET", "", 200), `"unread":1`) {
		t.Fatal("read-all leaked to other user")
	}
}
