package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type CallFilter struct {
	User    string
	Persona string
	Reason  string
	Status  string
}

type AdminCall struct {
	ID       string    `json:"id"`
	Time     time.Time `json:"time"`
	Purpose  string    `json:"purpose"`
	Reason   string    `json:"reason"`
	User     *string   `json:"user"`
	Persona  *string   `json:"persona"`
	ThreadID *int64    `json:"-"`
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
	Photos   *int      `json:"photos"`
	Catchup  bool      `json:"catchup"`
}

type AdminSettings struct {
	Limit      int64      `json:"limit"`
	Paused     bool       `json:"paused"`
	Models     []string   `json:"models"`
	Scheduler  string     `json:"scheduler"`
	LastActive *time.Time `json:"lastActive"`
	Time       time.Time  `json:"time"`
}

func (l Ledger) GetSettings(ctx context.Context) (AdminSettings, error) {
	var s AdminSettings
	err := l.Pool.QueryRow(ctx, `SELECT monthly_limit_micros,ai_calls_paused,allowed_models,world_scheduler_state,last_user_active_at,now()
FROM app_settings WHERE singleton`).Scan(&s.Limit, &s.Paused, &s.Models, &s.Scheduler, &s.LastActive, &s.Time)
	return s, err
}

func (l Ledger) ListCalls(ctx context.Context, f CallFilter) ([]AdminCall, error) {
	rows, err := l.Pool.Query(ctx, `SELECT call_id::text,started_at,purpose,trigger_reason,involved_user_id::text,persona_id,thread_id,ref_id,
attempt_no,model,status,reserved_micros,settled_micros,input_tokens,output_tokens,thinking_tokens,latency_ms,error_code,
CASE WHEN jsonb_typeof(trigger_meta->'photo_count')='number' THEN (trigger_meta->>'photo_count')::int END,
coalesce(trigger_meta->'catchup'='true'::jsonb,false)
FROM ai_budget_ledger
WHERE ($1='' OR involved_user_id::text=$1) AND ($2='' OR persona_id=$2)
AND ($3='' OR trigger_reason=$3) AND ($4='' OR status=$4)
AND started_at>=least(date_trunc('month',now(),'UTC'),now()-interval '7 days')
ORDER BY started_at DESC,call_id`, f.User, f.Persona, f.Reason, f.Status)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AdminCall])
}
