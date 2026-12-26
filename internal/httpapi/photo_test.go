package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func TestPrivateETag(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at) VALUES(1,1,1,'user','[]','',now()),(2,1,2,'persona','[]','',now());
INSERT INTO letter_photos(letter_id,source,object_key,thumb_object_key,width,height,catalog_photo_id) VALUES(1,'user_upload','full','thumb',1,1,NULL),(2,'persona_catalog','catalog','small',1,1,'a');`); err != nil {
		t.Fatal(err)
	}
	var upload, catalog string
	if err := p.QueryRow(ctx, "SELECT max(id::text) FILTER(WHERE letter_id=1),max(id::text) FILTER(WHERE letter_id=2) FROM letter_photos").Scan(&upload, &catalog); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	var calls int
	m := Media{API: API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}}, Avatars: map[string]string{"a": "avatar"}, Get: func(_ context.Context, key string) ([]byte, error) { calls++; return []byte(key), nil }}
	m.Register(mux)
	tokens := []string{"", base64.RawURLEncoding.EncodeToString(make([]byte, 32)), base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))}
	for _, id := range []int{1, 2} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(tokens[id]), id); err != nil {
			t.Fatal(err)
		}
	}
	get := func(id int, path, etag string, code int, body string) string {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, "GET", "/api/"+path, nil)
		req.Header.Set("Cookie", sessionCookie+"="+tokens[id])
		req.Header.Set("If-None-Match", etag)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if res.Code != code || res.Body.String() != body {
			t.Fatal(code, res.Code)
		}
		return res.Header().Get("ETag")
	}
	get(1, "photos/"+upload, "*", 403, "")
	if _, err := p.Exec(ctx, "UPDATE letters SET delivered_at=now() WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	tag := get(1, "photos/"+upload+"?size=thumb", "", 200, "thumb")
	if tag == "" {
		t.Fatal("etag")
	}
	get(1, "photos/"+upload+"?size=thumb", tag, 304, "")
	get(1, "photos/"+upload+"?size=full", tag, 200, "full")
	get(2, "photos/"+upload+"?size=thumb", tag, 403, "")
	get(1, "photos/"+catalog, "*", 403, "")
	get(0, "avatars/a", "*", 401, "")
	get(1, "avatars/a", "", 200, "avatar")
	if _, err := p.Exec(ctx, `UPDATE letters SET delivered_at=now() WHERE id=2;
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(3,1,3,'persona','[]','',now(),now());
INSERT INTO letter_photos(letter_id,source,object_key,thumb_object_key,width,height,catalog_photo_id) VALUES(3,'persona_catalog','catalog','small',1,1,'a')`); err != nil {
		t.Fatal(err)
	}
	var another string
	if err := p.QueryRow(ctx, "SELECT id::text FROM letter_photos WHERE letter_id=3").Scan(&another); err != nil || another == catalog {
		t.Fatal(err)
	}
	get(1, "photos/"+another, "", 200, "catalog")
	get(2, "photos/"+catalog, "*", 403, "")
	if calls != 4 {
		t.Fatal(calls)
	}
}
