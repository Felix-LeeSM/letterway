package httpapi

import (
	"net/http"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	authstore "github.com/Felix-LeeSM/heyagent/internal/auth/store"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
)

func (a API) RegisterAudit(mux *http.ServeMux, roster [16]persona.Sheet, workerEnabled bool) {
	mux.HandleFunc("GET /api/admin/llm-calls", a.Guard(true, a.calls))
	mux.HandleFunc("GET /api/admin/world-status", a.Guard(true, func(w http.ResponseWriter, r *http.Request, u auth.Account) {
		a.status(w, r, u, roster, workerEnabled)
	}))
}

type adminCallView struct {
	ID       string    `json:"id"`
	Time     time.Time `json:"time"`
	Purpose  string    `json:"purpose"`
	Reason   string    `json:"reason"`
	User     *string   `json:"user"`
	Name     *string   `json:"name"`
	Handle   *string   `json:"handle"`
	Persona  *string   `json:"persona"`
	Ref      int64     `json:"ref"`
	Attempt  int       `json:"attempt"`
	Model    string    `json:"model"`
	Status   string    `json:"status"`
	Reserved int64     `json:"reserved"`
	Cost     *int64    `json:"cost"`
	Input    *int64    `json:"input"`
	Output   *int64    `json:"output"`
	Thinking *int64    `json:"thinking"`
	Latency  *int64    `json:"latency"`
	Error    *string   `json:"error"`
	Letters  int       `json:"letters"`
	Photos   *int      `json:"photos"`
	Catchup  bool      `json:"catchup"`
}

func (a API) calls(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	ctx := r.Context()
	q := r.URL.Query()
	rows, err := a.Budget.ListCalls(ctx, billing.CallFilter{
		User:    q.Get("user"),
		Persona: q.Get("persona"),
		Reason:  q.Get("reason"),
		Status:  q.Get("status"),
	})
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	users, err := a.Accounts.ListUsers(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	userByID := make(map[string]authstore.AdminUser, len(users))
	for _, u := range users {
		userByID[u.ID] = u
	}
	refs := make([]mail.JobInputRef, 0, len(rows))
	for _, row := range rows {
		if row.ThreadID != nil {
			refs = append(refs, mail.JobInputRef{JobID: row.Ref, ThreadID: *row.ThreadID})
		}
	}
	counts, err := a.Mail.JobInputCounts(ctx, refs)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	result := make([]adminCallView, 0, len(rows))
	for _, row := range rows {
		item := adminCallView{
			ID:       row.ID,
			Time:     row.Time,
			Purpose:  row.Purpose,
			Reason:   row.Reason,
			User:     row.User,
			Persona:  row.Persona,
			Ref:      row.Ref,
			Attempt:  row.Attempt,
			Model:    row.Model,
			Status:   row.Status,
			Reserved: row.Reserved,
			Cost:     row.Cost,
			Input:    row.Input,
			Output:   row.Output,
			Thinking: row.Thinking,
			Latency:  row.Latency,
			Error:    row.Error,
			Photos:   row.Photos,
			Catchup:  row.Catchup,
		}
		if row.User != nil {
			if u, ok := userByID[*row.User]; ok {
				item.Name = u.Name
				item.Handle = u.Handle
			}
		}
		if row.ThreadID != nil {
			item.Letters = counts[mail.JobInputRef{JobID: row.Ref, ThreadID: *row.ThreadID}]
		}
		result = append(result, item)
	}
	respond(w, result)
}

type adminPersonaView struct {
	public.AdminPersona
	Name     string `json:"name,omitempty"`
	City     string `json:"city,omitempty"`
	Country  string `json:"country,omitempty"`
	Language string `json:"language,omitempty"`
	Job      string `json:"job,omitempty"`
	Zone     string `json:"zone,omitempty"`
}

func (a API) status(w http.ResponseWriter, r *http.Request, _ auth.Account, roster [16]persona.Sheet, workerEnabled bool) {
	ctx := r.Context()
	settings, err := a.Budget.GetSettings(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	states, err := a.World.ListAdminStates(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	users, err := a.Accounts.ListUsers(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	queue, err := a.Mail.ListActiveJobs(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	byID := make(map[string]persona.Sheet, len(roster))
	languages := make(map[string]string, len(roster))
	for _, s := range roster {
		if s.PersonaID == "" {
			continue
		}
		byID[s.PersonaID] = s
		languages[s.PersonaID] = s.Profile.PrimaryLanguage
	}
	people := make([]adminPersonaView, 0, len(states))
	for _, st := range states {
		if st.Episodes == nil {
			st.Episodes = []public.AdminEpisode{}
		}
		if st.Events == nil {
			st.Events = []public.AdminEvent{}
		}
		v := adminPersonaView{AdminPersona: st}
		if s, found := byID[st.ID]; found {
			v.Name = s.Profile.DisplayName.Text
			v.City = s.Profile.CurrentCity.Text
			v.Country = s.Profile.Country.Text
			v.Language = s.Profile.PrimaryLanguage
			v.Job = s.Base.EducationAndWork.Text
			v.Zone = s.Profile.TimeZone
		}
		people = append(people, v)
	}
	if users == nil {
		users = []authstore.AdminUser{}
	}
	if queue == nil {
		queue = []mail.AdminJob{}
	}
	respond(w, map[string]any{
		"limit":         settings.Limit,
		"paused":        settings.Paused,
		"models":        settings.Models,
		"scheduler":     settings.Scheduler,
		"lastActive":    settings.LastActive,
		"time":          settings.Time,
		"people":        people,
		"users":         users,
		"queue":         queue,
		"languages":     languages,
		"workerEnabled": workerEnabled,
	})
}
