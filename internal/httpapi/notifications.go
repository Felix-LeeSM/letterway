package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func (a API) RegisterAlerts(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/notifications", a.Guard(false, a.alerts))
	mux.HandleFunc("PUT /api/notifications/read-all", a.Guard(false, a.readAllAlerts))
	mux.HandleFunc("PUT /api/notifications/{id}", a.Guard(false, a.alerts))
}

func (a API) readAllAlerts(w http.ResponseWriter, r *http.Request, user auth.Account) {
	if err := a.Mail.MarkAllNotificationsRead(r.Context(), user.ID); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a API) alerts(w http.ResponseWriter, r *http.Request, user auth.Account) {
	ctx := r.Context()
	if r.Method == http.MethodPut {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		err = a.Mail.MarkNotificationRead(ctx, user.ID, id)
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
	items, unread, err := a.Mail.ListNotifications(ctx, user.ID)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if items == nil {
		items = []mail.NotificationRow{}
	}
	respond(w, map[string]any{"items": items, "unread": unread})
}
