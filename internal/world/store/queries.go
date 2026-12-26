package store

import (
	"context"
	"errors"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("world persona not found")
	ErrConflict = errors.New("world state conflict")
)

type Store struct{ Pool *pgxpool.Pool }

type AdminAnchors struct {
	Meal    string `json:"meal"`
	Commute string `json:"commute"`
	Detail  string `json:"detail"`
}

type AdminEpisode struct {
	Date string `json:"date"`
	Text string `json:"text"`
	Kind string `json:"kind"`
}

type AdminEvent struct {
	Date   string `json:"date"`
	WorkID string `json:"workId"`
	Kind   string `json:"kind"`
}

type AdminPersona struct {
	ID        string         `json:"id"`
	Date      string         `json:"date"`
	Status    string         `json:"status"`
	Headline  string         `json:"headline"`
	Goal      *string        `json:"goal"`
	Next      time.Time      `json:"next"`
	Retry     *time.Time     `json:"retry"`
	Lease     *time.Time     `json:"lease"`
	Error     *string        `json:"error"`
	Catchup   bool           `json:"catchup"`
	Anchors   AdminAnchors   `json:"anchors"`
	Pending   int            `json:"pending"`
	Completed int            `json:"completed"`
	Episodes  []AdminEpisode `json:"episodes"`
	Events    []AdminEvent   `json:"events"`
}

func (s Store) Sync(ctx context.Context, ids Population, now time.Time, activity bool) error {
	return ids.Sync(ctx, s.Pool, now, activity)
}

func (s Store) Statuses(ctx context.Context, ids []string) (map[string]string, error) {
	out := make(map[string]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.Pool.Query(ctx, "SELECT persona_id,current_status FROM persona_world_state WHERE persona_id=ANY($1)", ids)
	if err != nil {
		return nil, err
	}
	var id, status string
	_, err = pgx.ForEachRow(rows, []any{&id, &status}, func() error {
		out[id] = status
		return nil
	})
	return out, err
}

func (s Store) ListAdminStates(ctx context.Context) ([]AdminPersona, error) {
	rows, err := s.Pool.Query(ctx, `SELECT jsonb_build_object(
'id',persona_id,'date',local_date,'status',status,'headline',current_status,'goal',active_goal_note,
'next',next_tick_at,'retry',next_attempt_at,'lease',lease_until,'error',last_error_code,'catchup',pending_catchup,
'anchors',CASE WHEN jsonb_typeof(daily_anchors)='object' THEN jsonb_build_object('meal',coalesce(daily_anchors->>'meal_note',''),'commute',coalesce(daily_anchors->>'commute_note',''),'detail',coalesce(daily_anchors->>'small_detail','')) ELSE jsonb_build_object('meal','','commute','','detail','') END,
'pending',(SELECT count(*) FROM persona_schedules s WHERE s.persona_id=p.persona_id AND status='scheduled'),
'completed',(SELECT count(*) FROM persona_schedules s WHERE s.persona_id=p.persona_id AND status='completed'),
'episodes',ARRAY(SELECT jsonb_build_object('date',occurred_on,'text',summary,'kind',density_kind) FROM persona_episodes e WHERE e.persona_id=p.persona_id ORDER BY seq DESC LIMIT 6),
'events',ARRAY(SELECT jsonb_build_object('date',to_char(occurred_at AT TIME ZONE 'UTC','YYYY-MM-DD'),'workId',work_id,'kind',kind) FROM persona_events ev WHERE ev.persona_id=p.persona_id ORDER BY occurred_at DESC,event_id DESC LIMIT 6))
FROM persona_world_state p ORDER BY next_tick_at`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[AdminPersona])
}

func (s Store) SetPaused(ctx context.Context, personaID string, paused bool) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var status string
		var retry *time.Time
		err := tx.QueryRow(ctx, "SELECT status,next_attempt_at FROM persona_world_state WHERE persona_id=$1 FOR UPDATE", personaID).Scan(&status, &retry)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		next, err := world.AdminPauseTransition(status, retry != nil, paused)
		if err != nil {
			return ErrConflict
		}
		_, err = tx.Exec(ctx, "UPDATE persona_world_state SET status=$2,lease_generation=lease_generation+1,lease_until=NULL WHERE persona_id=$1", personaID, next)
		return err
	})
}
