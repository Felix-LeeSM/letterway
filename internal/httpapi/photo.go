package httpapi

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
)

type Media struct {
	API
	Avatars map[string]string
	Get     func(context.Context, string) ([]byte, error)
}

func (m Media) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/photos/{id}", m.Guard(false, m.attachment))
	mux.HandleFunc("GET /api/avatars/{id}", m.Guard(false, m.avatar))
}

func (m Media) avatar(w http.ResponseWriter, r *http.Request, user auth.Account) {
	key := m.Avatars[r.PathValue("id")]
	if key == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	m.serve(w, r, user, photos.Photo{Source: photos.Avatar}, key)
}

func (m Media) attachment(w http.ResponseWriter, r *http.Request, user auth.Account) {
	rec, err := m.Mail.LookupPhoto(r.Context(), r.PathValue("id"))
	if errors.Is(err, mail.ErrNotFound) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	key := rec.Full
	switch r.URL.Query().Get("size") {
	case "thumb":
		key = rec.Thumb
	case "full", "":
	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	m.serve(w, r, user, rec.Photo, key)
}

func (m Media) serve(w http.ResponseWriter, r *http.Request, user auth.Account, p photos.Photo, key string) {
	etag := fmt.Sprintf(`"%x"`, sha256.Sum256([]byte(key)))
	decision := p.Read(user.ID, etag, r.Header.Get("If-None-Match"))
	if decision == photos.Denied {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("ETag", etag)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if decision == photos.NotModified {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if m.Get == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	data, err := m.Get(r.Context(), key)
	if err != nil {
		w.Header().Del("ETag")
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(data)
}
