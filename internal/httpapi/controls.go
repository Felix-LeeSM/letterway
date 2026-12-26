package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	authstore "github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
)

type Controls struct {
	API
	Ledger billing.Ledger
	Worker mail.Worker
}

func (c Controls) Register(mux *http.ServeMux) {
	for _, path := range []string{"POST /api/admin/invites", "POST /api/admin/recovery-codes"} {
		mux.HandleFunc(path, c.Guard(true, c.code))
	}
	mux.HandleFunc("PATCH /api/admin/settings", c.Guard(true, c.settings))
	mux.HandleFunc("POST /api/admin/reply-jobs/{id}/{action}", c.Guard(true, c.job))
	mux.HandleFunc("PATCH /api/admin/world/{id}/pause", c.Guard(true, c.world))
	mux.HandleFunc("POST /api/admin/world/{id}/tick", c.Guard(true, c.world))
}

func decodeAdmin(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	return true
}

func (c Controls) code(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	var err error
	if r.URL.Path == "/api/admin/invites" {
		err = c.Accounts.CreateInvite(r.Context(), token)
	} else {
		var body struct{ User string }
		if !decodeAdmin(w, r, &body) {
			return
		}
		id, e := strconv.ParseInt(body.User, 10, 64)
		if e != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		err = c.Accounts.CreateRecoveryCode(r.Context(), token, id)
	}
	if errors.Is(err, authstore.ErrConflict) {
		w.WriteHeader(http.StatusConflict)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, map[string]string{"code": token})
}

func (c Controls) settings(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	var body struct {
		Limit  *int64
		Models []string
		Paused *bool
	}
	if !decodeAdmin(w, r, &body) {
		return
	}
	valid, err := budget.ValidateSettings(body.Limit, body.Models, body.Paused, c.Worker.World.Model)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := c.Ledger.Configure(r.Context(), valid.Limit, valid.Models, valid.Paused); err != nil {
		if errors.Is(err, budget.ErrLimit) {
			w.WriteHeader(http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) job(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	action := r.PathValue("action")
	if err != nil || (action != "retry" && action != "abandon") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = c.Mail.AdminTransitionJob(r.Context(), id, action, c.Worker.World.Roster, c.Worker.World.Clock())
	if errors.Is(err, mail.ErrConflict) {
		w.WriteHeader(http.StatusConflict)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) world(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id := r.PathValue("id")
	for i, s := range c.Worker.World.Roster {
		if s.PersonaID != id {
			continue
		}
		if r.Method == http.MethodPost {
			if c.Worker.World.Model == "" {
				w.WriteHeader(http.StatusConflict)
				return
			}
			if err := c.Worker.World.Tick(r.Context(), i, "manual"); err != nil {
				if errors.Is(err, public.ErrUnavailable) || errors.Is(err, budget.ErrLimit) || errors.Is(err, gemini.ErrTemporary) || errors.Is(err, gemini.ErrResponse) || errors.Is(err, gemini.ErrConfig) {
					w.WriteHeader(http.StatusConflict)
					return
				}
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		} else {
			var body struct{ Paused *bool }
			if !decodeAdmin(w, r, &body) {
				return
			}
			if body.Paused == nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			err := c.World.SetPaused(r.Context(), id, *body.Paused)
			if errors.Is(err, public.ErrNotFound) {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if errors.Is(err, public.ErrConflict) {
				w.WriteHeader(http.StatusConflict)
				return
			}
			if err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}
