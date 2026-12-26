package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

const sessionCookie = "__Host-heyagent"
const flowCookie = "__Host-ceremony"

type API struct {
	Accounts store.Store
	Mail     mail.Store
	World    public.Store
	Budget   billing.Ledger
	Passkeys *webauthn.WebAuthn
}

type Site struct{ Local bool }

func (s Site) origin() string {
	if s.Local {
		return "http://localhost:5173"
	}
	return auth.Origin
}

func Register(m *http.ServeMux, a store.Store) error { return Site{}.Register(m, a) }
func (s Site) Register(mux *http.ServeMux, accounts store.Store) error {
	rp := "heyagent.makana.cc"
	if s.Local {
		rp = "localhost"
	}
	wa, err := webauthn.New(&webauthn.Config{
		RPID: rp, RPDisplayName: "Hey Agent", RPOrigins: []string{s.origin()},
		AuthenticatorSelection: protocol.AuthenticatorSelection{UserVerification: protocol.VerificationRequired, ResidentKey: protocol.ResidentKeyRequirementRequired},
	})
	if err != nil {
		return err
	}
	api := API{Accounts: accounts, Passkeys: wa}
	mux.HandleFunc("GET /api/profile", api.Guard(false, api.profile))
	mux.HandleFunc("PUT /api/profile", api.Guard(false, api.profile))
	mux.HandleFunc("POST /api/auth/codes/preview", api.begin)
	mux.HandleFunc("POST /api/auth/register/start", api.begin)
	mux.HandleFunc("POST /api/auth/login/start", api.begin)
	mux.HandleFunc("POST /api/auth/finish", api.finish)
	mux.HandleFunc("POST /api/auth/logout", api.logout)
	mux.HandleFunc("GET /api/session", api.Guard(false, func(w http.ResponseWriter, _ *http.Request, a auth.Account) { respond(w, a) }))
	return nil
}

func Protect(next http.Handler) http.Handler { return Site{}.Protect(next) }
func (s Site) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Method != "GET" && r.Method != "HEAD" && (len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != s.origin()) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.RawQuery != "" && len(r.URL.Path) >= 10 && r.URL.Path[:10] == "/api/auth/" {
			deny(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a API) Guard(admin bool, next func(http.ResponseWriter, *http.Request, auth.Account)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			deny(w)
			return
		}
		account, err := a.Accounts.Session(r.Context(), c.Value)
		if errors.Is(err, store.ErrDenied) {
			deny(w)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if !account.Allows(admin) {
			deny(w)
			return
		}
		next(w, r, account)
	}
}

func deny(w http.ResponseWriter) { w.WriteHeader(http.StatusUnauthorized) }
func respond(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
func cookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}
func random() []byte {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return b
}

func (a API) begin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var options any
	var data *webauthn.SessionData
	var err error
	var hash []byte
	if r.URL.Path == "/api/auth/login/start" {
		options, data, err = a.Passkeys.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	} else {
		var body struct {
			Code string `json:"code"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		dec.DisallowUnknownFields()
		if dec.Decode(&body) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) || !auth.Valid(body.Code) {
			deny(w)
			return
		}
		hash = auth.Digest(body.Code)
		u, e := a.Accounts.Preview(ctx, hash)
		if errors.Is(e, store.ErrDenied) {
			deny(w)
			return
		}
		if e != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if r.URL.Path == "/api/auth/codes/preview" {
			respond(w, map[string]bool{"recovery": u.ID > 0})
			return
		}
		if u.ID == 0 {
			u.Handle = random()
		}
		options, data, err = a.Passkeys.BeginRegistration(u, webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired))
	}
	token := base64.RawURLEncoding.EncodeToString(random())
	if err != nil {
		deny(w)
		return
	}
	if err = a.Accounts.Save(ctx, token, data, hash); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	cookie(w, flowCookie, token, 300)
	respond(w, options)
}

func (a API) finish(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	c, err := r.Cookie(flowCookie)
	if err != nil || !auth.Valid(c.Value) {
		deny(w)
		return
	}
	data, hash, err := a.Accounts.Take(ctx, c.Value)
	if errors.Is(err, store.ErrDenied) {
		deny(w)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	cookie(w, flowCookie, "", -1)
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	var credential *webauthn.Credential
	u := store.User{Handle: data.UserID}
	if hash != nil {
		credential, err = a.Passkeys.FinishRegistration(u, data, r)
	} else {
		var user webauthn.User
		var lookupErr error
		user, credential, err = a.Passkeys.FinishPasskeyLogin(func(id, handle []byte) (webauthn.User, error) {
			resolved, e := a.Accounts.Lookup(ctx, id, handle)
			lookupErr = e
			return resolved, e
		}, data, r)
		if lookupErr != nil && !errors.Is(lookupErr, store.ErrDenied) {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if err == nil {
			typed, ok := user.(store.User)
			if !ok {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			u = typed
		}
	}
	if err != nil {
		deny(w)
		return
	}
	token := base64.RawURLEncoding.EncodeToString(random())
	if err = a.Accounts.Finish(ctx, u, credential, hash, token); err != nil {
		if errors.Is(err, store.ErrDenied) {
			deny(w)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	cookie(w, sessionCookie, token, int(auth.SessionLifetime.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

func (a API) logout(w http.ResponseWriter, r *http.Request) {
	cookie(w, sessionCookie, "", -1)
	cookie(w, flowCookie, "", -1)
	w.Header().Set("Clear-Site-Data", `"cache"`)
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err = a.Accounts.DeleteSession(r.Context(), c.Value); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
