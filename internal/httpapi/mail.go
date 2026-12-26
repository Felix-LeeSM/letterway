package httpapi

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/Felix-LeeSM/heyagent/internal/photos/objectstore"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
)

type Mail struct {
	API
	Roster  [16]persona.Sheet
	Storage objectstore.Store
	Clock   func() time.Time
}

func (m Mail) Register(mux *http.ServeMux) {
	for path, handler := range map[string]func(http.ResponseWriter, *http.Request, auth.Account){
		"GET /api/people": m.people, "GET /api/people/{id}": m.people,
		"PUT /api/people/{id}/favourite": m.favourite, "DELETE /api/people/{id}/favourite": m.favourite,
		"PUT /api/threads/{id}/read/{letter}": m.read, "GET /api/inbox": m.inbox, "GET /api/threads/{id}": m.thread, "POST /api/threads/{id}": m.send,
	} {
		mux.HandleFunc(path, m.Guard(false, func(w http.ResponseWriter, r *http.Request, a auth.Account) {
			var ids public.Population
			for i, s := range m.Roster {
				ids[i] = s.PersonaID
			}
			if m.World.Sync(r.Context(), ids, m.Clock(), true) != nil {
				unavailable(w)
				return
			}
			handler(w, r, a)
		}))
	}
}

func unavailable(w http.ResponseWriter) { w.WriteHeader(http.StatusServiceUnavailable) }

func (m Mail) find(id string) (persona.Sheet, bool) {
	for _, s := range m.Roster {
		if id != "" && s.PersonaID == id {
			return s, true
		}
	}
	return persona.Sheet{}, false
}

func (m Mail) people(w http.ResponseWriter, r *http.Request, a auth.Account) {
	q := r.URL.Query()
	targetID := r.PathValue("id")
	selected := make([]persona.Sheet, 0, len(m.Roster))
	ids := make([]string, 0, len(m.Roster))
	for _, s := range m.Roster {
		p := s.Profile
		if s.PersonaID == "" || targetID != "" && s.PersonaID != targetID || q.Get("language") != "" && p.PrimaryLanguage != q.Get("language") || q.Get("trait") != "" && !slices.Contains(p.Traits, q.Get("trait")) {
			continue
		}
		selected = append(selected, s)
		ids = append(ids, s.PersonaID)
	}
	if len(selected) == 0 {
		if targetID != "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		respond(w, []map[string]any{})
		return
	}
	statuses, err := m.World.Statuses(r.Context(), ids)
	if err != nil {
		unavailable(w)
		return
	}
	favourites, err := m.Mail.Favourites(r.Context(), a.ID, ids)
	if err != nil {
		unavailable(w)
		return
	}
	out := make([]map[string]any, 0, len(selected))
	for _, s := range selected {
		status, ok := statuses[s.PersonaID]
		if !ok {
			unavailable(w)
			return
		}
		p := s.Profile
		interests := make([]string, 0, len(p.Interests))
		for _, item := range p.Interests {
			if item.Text != "" {
				interests = append(interests, item.Text)
			}
		}
		row := map[string]any{
			"id":           s.PersonaID,
			"name":         p.DisplayName.Text,
			"handle":       p.Handle,
			"age":          p.DisplayAge,
			"gender":       p.Gender,
			"hometown":     p.Hometown.Text,
			"city":         p.CurrentCity.Text,
			"country":      p.Country.Text,
			"hometownNote": p.HometownNote.Text,
			"quote":        p.ShortQuote.Text,
			"language":     p.PrimaryLanguage,
			"status":       status,
			"favourite":    favourites[s.PersonaID],
			"traits":       p.Traits,
			"interests":    interests,
			"about":        p.AboutMe.Text,
			"avatar":       p.AvatarPhotoID,
			"zone":         p.TimeZone,
			"distance":     p.DistanceKm,
			"pace":         p.ReplyPaceLabel.Text,
		}
		if targetID != "" {
			respond(w, row)
			return
		}
		out = append(out, row)
	}
	respond(w, out)
}

func (m Mail) favourite(w http.ResponseWriter, r *http.Request, a auth.Account) {
	s, ok := m.find(r.PathValue("id"))
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err := m.Mail.SetFavourite(r.Context(), a.ID, s.PersonaID, r.Method == http.MethodPut); err != nil {
		unavailable(w)
		return
	}
	respond(w, true)
}

func (m Mail) send(w http.ResponseWriter, r *http.Request, a auth.Account) {
	s, ok := m.find(r.PathValue("id"))
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 9<<20)
	reader, err := r.MultipartReader()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var files [][]byte
	var text string
	seen := false
	for {
		part, e := reader.NextPart()
		if errors.Is(e, io.EOF) {
			break
		}
		if e != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch part.FormName() {
		case "text":
			raw, e := io.ReadAll(io.LimitReader(part, 8001))
			if e != nil || seen || len(raw) > 8000 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			text = string(raw)
			seen = true
		case "photos":
			if len(files) >= letters.MaxInputPhotos {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			raw, e := io.ReadAll(io.LimitReader(part, (4<<20)+1))
			if e != nil || len(raw) > 4<<20 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			files = append(files, raw)
		default:
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	if !(letters.Input{Text: text, Photos: len(files)}).Valid() {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	var uploads []objectstore.Upload
	for _, file := range files {
		if m.Storage.Bucket == nil {
			unavailable(w)
			return
		}
		img, err := photos.Normalize(file)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		u, err := m.Storage.Upload(ctx, img)
		if err != nil {
			unavailable(w)
			return
		}
		uploads = append(uploads, u)
	}
	if err := m.Mail.SaveUserLetter(ctx, s, a.ID, text, uploads, m.Clock()); err != nil {
		unavailable(w)
		return
	}
	respond(w, true)
}

func (m Mail) inbox(w http.ResponseWriter, r *http.Request, a auth.Account) {
	rows, err := m.Mail.ListInbox(r.Context(), a.ID)
	if err != nil {
		unavailable(w)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		s, _ := m.find(row.PersonaID)
		out = append(out, map[string]any{
			"personaId": row.PersonaID,
			"name":      s.Profile.DisplayName.Text,
			"city":      s.Profile.CurrentCity.Text,
			"language":  s.Profile.PrimaryLanguage,
			"zone":      s.Profile.TimeZone,
			"distance":  s.Profile.DistanceKm,
			"preview":   row.Preview,
			"unread":    row.Unread,
			"state":     row.State,
			"lastAt":    row.LastAt,
			"due":       row.Due,
			"hasPhoto":  row.HasPhoto,
		})
	}
	respond(w, out)
}

func (m Mail) thread(w http.ResponseWriter, r *http.Request, a auth.Account) {
	s, ok := m.find(r.PathValue("id"))
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	view, err := m.Mail.GetThread(r.Context(), a.ID, s.PersonaID)
	if err != nil {
		unavailable(w)
		return
	}
	respond(w, view)
}

func (m Mail) read(w http.ResponseWriter, r *http.Request, a auth.Account) {
	err := m.Mail.MarkThreadRead(r.Context(), a.ID, r.PathValue("id"), r.PathValue("letter"))
	if errors.Is(err, mail.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		unavailable(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
