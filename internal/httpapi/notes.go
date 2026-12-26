package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func (a API) RegisterNotes(mux *http.ServeMux, languages map[string]string) {
	handler := a.Guard(false, func(w http.ResponseWriter, r *http.Request, user auth.Account) {
		a.notes(w, r, user, languages)
	})
	mux.HandleFunc("GET /api/notes", handler)
	mux.HandleFunc("GET /api/notes/{id}", handler)
	mux.HandleFunc("PUT /api/notes/{id}", handler)
	mux.HandleFunc("DELETE /api/notes/{id}", handler)
}

func (a API) notes(w http.ResponseWriter, r *http.Request, user auth.Account, languages map[string]string) {
	ctx := r.Context()
	var id int64
	if value := r.PathValue("id"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		id = parsed
	}
	if r.Method == http.MethodPut || r.Method == http.MethodDelete {
		err := a.Mail.SetNoteSaved(ctx, user.ID, id, r.Method == http.MethodPut)
		if errors.Is(err, mail.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	notes, err := a.Mail.ListNotes(ctx, user.ID, id)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	for _, note := range notes {
		if personaID, ok := note["persona"].(string); ok {
			if lang := languages[personaID]; lang != "" {
				note["language"] = lang
			}
		}
	}
	if id > 0 {
		if len(notes) != 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		respond(w, notes[0])
		return
	}
	respond(w, notes)
}
