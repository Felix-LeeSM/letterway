package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
)

func (a API) profile(w http.ResponseWriter, r *http.Request, user auth.Account) {
	ctx := r.Context()
	var p auth.Profile
	if r.Method == http.MethodPut {
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		dec.DisallowUnknownFields()
		if dec.Decode(&p) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) || !p.Valid() {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := a.Accounts.SaveProfile(ctx, user.ID, p); err != nil {
			if errors.Is(err, store.ErrConflict) {
				w.WriteHeader(http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
	} else {
		var err error
		p, err = a.Accounts.GetProfile(ctx, user.ID)
		if errors.Is(err, store.ErrNotFound) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
	}
	respond(w, p)
}
