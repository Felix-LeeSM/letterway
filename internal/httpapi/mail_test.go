package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/photos/objectstore"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
)

func TestOwnerMail(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())`); err != nil {
		t.Fatal(err)
	}
	token := func(n int) string {
		return base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{byte(n & 255)}, 32))
	}
	for _, id := range []int{1, 2} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(token(id)), id); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	m := Mail{API: API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}}, Clock: func() time.Time { return time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC) }}
	m.Roster[0] = persona.Sheet{
		PersonaID: "a",
		Profile: persona.Profile{
			DisplayName:     persona.NaturalText{Text: "はるか"},
			Handle:          "@haruka",
			DisplayAge:      27,
			Gender:          "female",
			Hometown:        persona.NaturalText{Text: "도쿄"},
			CurrentCity:     persona.NaturalText{Text: "도쿄"},
			Country:         persona.NaturalText{Text: "일본"},
			HometownNote:    persona.NaturalText{Text: "오래된 사진관 골목"},
			ShortQuote:      persona.NaturalText{Text: "帰りにポストの影を撮った。"},
			TimeZone:        "Asia/Tokyo",
			DistanceKm:      1160,
			ReplyTempo:      "hours_to_day",
			ScheduleProfile: "weekday_office",
			PrimaryLanguage: "ja",
			Traits:          []string{"담백함"},
			Interests:       []persona.NaturalText{{Text: "필름 사진"}},
			Dislikes:        []persona.NaturalText{{Text: "SECRET_DISLIKE"}},
			VisualBrief:     persona.NaturalText{Text: "SECRET_VISUAL_BRIEF"},
		},
		Boundaries: []persona.NaturalText{{Text: "SECRET_BOUNDARY"}},
	}
	m.Register(mux)
	call := func(id int, method, path, text string, code int) string {
		t.Helper()
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		if form.WriteField("text", text) != nil || form.Close() != nil {
			t.Fatal("form")
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/"+path, &buf)
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: token(id), Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		req.Header.Set("Origin", auth.Origin)
		req.Header.Set("Content-Type", form.FormDataContentType())
		res := httptest.NewRecorder()
		Protect(mux).ServeHTTP(res, req)
		if res.Code != code {
			t.Fatal(path, res.Code)
		}
		return res.Body.String()
	}
	call(0, "GET", "inbox", "", 401)
	call(1, "PUT", "people/a/favourite", "", 200)
	for _, path := range []string{"people?language=ja", "people/a"} {
		peopleBody := call(1, "GET", path, "", 200)
		for _, want := range []string{`"favourite":true`, `"handle":"@haruka"`, `"age":27`, `"gender":"female"`, `"hometown":"도쿄"`, `"country":"일본"`, `"hometownNote":"오래된 사진관 골목"`, `"quote":"帰りにポストの影を撮った。"`, `"interests":["필름 사진"]`} {
			if !strings.Contains(peopleBody, want) {
				t.Fatalf("%s missing %s in %s", path, want, peopleBody)
			}
		}
		for _, secret := range []string{"SECRET_BOUNDARY", "SECRET_DISLIKE", "SECRET_VISUAL_BRIEF", "author_notes", "boundaries", "trusted", "dislikes", "visualBrief"} {
			if strings.Contains(peopleBody, secret) {
				t.Fatalf("%s leaked private field %s", path, secret)
			}
		}
	}
	call(1, "POST", "threads/a", "", 400)
	call(1, "POST", "threads/a", "private1", 200)
	call(1, "POST", "threads/a", "private2", 200)
	var joined int
	if err := p.QueryRow(ctx, "SELECT count(*) FROM reply_job_inputs").Scan(&joined); err != nil || joined != 2 {
		t.Fatal("merge", joined, err)
	}
	if _, err := p.Exec(ctx, `UPDATE reply_jobs SET status='scheduled',draft_payload='{"Body":[["secret"]]}',last_error_code='E_PRIVATE'`); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"inbox", "threads/a"} {
		own := call(1, "GET", path, "", 200)
		other := call(2, "GET", path, "", 200)
		if !strings.Contains(own, "private2") || strings.Contains(other, "private") || strings.Contains(own+other, "secret") || strings.Contains(own+other, "E_PRIVATE") {
			t.Fatal("scope", path)
		}
	}
	if _, err := p.Exec(ctx, `UPDATE threads SET unread_count=1,last_activity_at=now()-interval '2 hours';
INSERT INTO threads(user_id,persona_id) VALUES(1,'b');
INSERT INTO letters(thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) SELECT id,3,'persona','[["visible"]]','visible',now(),now() FROM threads WHERE persona_id='a'`); err != nil {
		t.Fatal(err)
	}
	list := call(1, "GET", "inbox", "", 200)
	if strings.Index(list, "visible") > strings.Index(list, `"personaId":"b"`) {
		t.Error("unread ordering")
	}
	for _, field := range []string{`"city":"도쿄"`, `"language":"ja"`, `"zone":"Asia/Tokyo"`, `"distance":1160`, `"lastAt":`, `"due":"20`, `"hasPhoto":false`} {
		if !strings.Contains(list, field) {
			t.Errorf("inbox missing %s in %s", field, list)
		}
	}
	if _, err := p.Exec(ctx, `INSERT INTO letter_photos(letter_id,source,catalog_photo_id,object_key,width,height)
SELECT id,'persona_catalog','a-snap-1','personas/a/a-snap-1/test.jpg',10,10 FROM letters WHERE sender='persona' LIMIT 1`); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call(1, "GET", "inbox", "", 200), `"hasPhoto":true`) {
		t.Error("inbox missing hasPhoto=true for latest letter with photo")
	}
	call(1, "GET", "threads/a", "", 200)
	if _, err := p.Exec(ctx, `INSERT INTO letter_notes(thread_id,letter_id,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
SELECT t.id,l.id,'nuance',1,1,'visible','alt','tip',now() FROM threads t JOIN letters l ON l.thread_id=t.id WHERE t.persona_id='a' AND l.sender='persona' LIMIT 1`); err != nil {
		t.Fatal(err)
	}
	threadBody := call(1, "GET", "threads/a", "", 200)
	var parsedThread struct {
		Letters []struct {
			From  string `json:"from"`
			Notes []struct {
				Kind string `json:"kind"`
			} `json:"notes"`
		} `json:"letters"`
	}
	if err := json.Unmarshal([]byte(threadBody), &parsedThread); err != nil {
		t.Fatalf("decode thread: %v (%s)", err, threadBody)
	}
	foundNuance := false
	for _, letter := range parsedThread.Letters {
		if letter.From == "persona" && len(letter.Notes) > 0 && letter.Notes[0].Kind == "nuance" {
			foundNuance = true
		}
	}
	if !foundNuance {
		t.Errorf("thread persona letter notes missing kind=nuance in %s", threadBody)
	}
	call(1, "HEAD", "threads/a", "", 200)
	if !strings.Contains(call(1, "GET", "inbox", "", 200), `"unread":1`) {
		t.Error("GET changed read state")
	}
	call(1, "PUT", "threads/a/read/3", "", 204)
	if strings.Contains(call(1, "GET", "inbox", "", 200), `"unread":1`) {
		t.Fatal("not marked read")
	}
}

type localStorage struct {
	dest *url.URL
	http.RoundTripper
}

func (l localStorage) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.URL.Scheme, req.URL.Host, req.Host = l.dest.Scheme, l.dest.Host, l.dest.Host
	return l.RoundTripper.RoundTrip(req)
}

func TestLetterPhotoUpload(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, "INSERT INTO users(id) VALUES(1)"); err != nil {
		t.Fatal(err)
	}
	token := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,1,now(),now()+interval '1 hour')", auth.Digest(token)); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer srv.Close()
	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localStorage{dest, srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()
	bucket, err := objectstore.New("synthetic", "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	m := Mail{API: API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}}, Storage: objectstore.Store{Bucket: &bucket, Pool: p}, Clock: func() time.Time { return time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC) }}
	m.Roster[0] = persona.Sheet{PersonaID: "a", Profile: persona.Profile{TimeZone: "Asia/Tokyo", ReplyTempo: "hours_to_day", ScheduleProfile: "weekday_office"}}
	mux := http.NewServeMux()
	m.Register(mux)
	for _, n := range []int{3, 2} {
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		for range n {
			part, e := form.CreateFormFile("photos", "test.jpg")
			if e != nil || jpeg.Encode(part, image.NewRGBA(image.Rect(0, 0, 10, 10)), nil) != nil {
				t.Fatal("photo")
			}
		}
		if form.Close() != nil {
			t.Fatal("body")
		}
		req := httptest.NewRequestWithContext(ctx, "POST", "/api/threads/a", &buf)
		req.Header.Set("Origin", auth.Origin)
		req.Header.Set("Cookie", sessionCookie+"="+token)
		req.Header.Set("Content-Type", form.FormDataContentType())
		res := httptest.NewRecorder()
		Protect(mux).ServeHTTP(res, req)
		if n == 3 && res.Code != 400 || n == 2 && res.Code != 200 {
			t.Fatal(n, res.Code)
		}
	}
	var ok bool
	if err = p.QueryRow(ctx, "SELECT count(*)=2 AND count(DISTINCT l.id)=1 AND bool_and(t.user_id=1 AND l.original_text='') FROM letter_photos f JOIN letters l ON f.letter_id=l.id JOIN threads t ON l.thread_id=t.id").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}
