package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Worker struct {
	Pool   *pgxpool.Pool
	Client gemini.Client
	Model  string
	Roster [16]persona.Sheet
	Clock  func() time.Time
}

var ErrUnavailable = errors.New("world not due")

type run struct {
	world.Tick
	tags                              []string
	id, date, density, prompt, reason string
	version                           int64
}

func (w Worker) prepare(ctx context.Context, i int, mode string, now time.Time) (run, error) {
	var r run
	s := w.Roster[i]
	r.id = s.PersonaID
	loc, err := time.LoadLocation(s.Profile.TimeZone)
	if err != nil {
		return r, err
	}
	r.date = now.In(loc).Format(time.DateOnly)
	err = pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		var status, goal, anchors string
		var retry, lease *time.Time
		if err := tx.QueryRow(ctx, `SELECT status,attempt_count,next_tick_at,next_attempt_at,lease_until,lease_generation,pending_catchup,version,current_status,coalesce(active_goal_note,''),daily_anchors::text
 FROM persona_world_state WHERE persona_id=$1 FOR UPDATE`, r.id).Scan(&r.Status, &r.Attempts, &r.Next, &retry, &lease, &r.Generation, &r.Catchup, &r.version, &status, &goal, &anchors); err != nil {
			return err
		}
		if retry != nil {
			r.Retry = *retry
		}
		if lease != nil {
			r.Lease = *lease
		}
		var scheduler world.Scheduler
		var last *time.Time
		if err := tx.QueryRow(ctx, "SELECT world_scheduler_state,last_user_active_at FROM app_settings").Scan(&scheduler.State, &last); err != nil {
			return err
		}
		if last != nil {
			scheduler.Last = *last
		}
		scheduler.People[i] = r.Tick
		if mode == "manual" && scheduler.People[i].Next.After(now) {
			scheduler.People[i].Next = now
		}
		t, ok := scheduler.Claim(now, i)
		if !ok || mode == "catchup" && (!t.Catchup || t.Status == "retrying") {
			return ErrUnavailable
		}
		r.Tick = t
		r.reason = "world_tick_regular"
		if t.Catchup {
			r.reason = "world_tick_catchup"
		}
		if mode == "manual" {
			r.reason = "world_tick_manual"
		}
		events, err := Snapshot(ctx, tx, r.id, now)
		if err != nil {
			return err
		}
		if err = tx.QueryRow(ctx, "SELECT version FROM persona_world_state WHERE persona_id=$1", r.id).Scan(&r.version); err != nil {
			return err
		}
		r.density = world.DensityForSlot(now.Unix()/302400, s.DensitySeed)
		for _, photo := range s.PhotoCatalog {
			r.tags = append(r.tags, photo.EpisodeTags...)
		}
		base := fmt.Sprintf("모든 문장은 한국어로 작성. JSON current_status(25자 이내), active_goal_note(80자 이내), episode_summary(180자 이내), daily_anchors 객체(meal_note, commute_note, small_detail), photo_tag(%v 중 하나 또는 null). 추천인을 추측하지 말 것. 현지 날짜 %s %s. 공백 요약 %t. 밀도 %s. 이전 상태 %s %s %s.\n%s", r.tags, r.date, now.In(loc).Weekday(), t.Catchup, r.density, status, goal, anchors, s.WorldPrompt())
		r.prompt = base
		for _, event := range events {
			line := fmt.Sprintf("\n%v", event)
			if len(r.prompt)+len(line) > 4000 {
				break
			}
			r.prompt += line
		}
		return nil
	})
	return r, err
}

func (w Worker) Tick(ctx context.Context, i int, mode string) error {
	if i < 0 || i >= 16 {
		return ErrUnavailable
	}
	now := w.Clock()
	r, err := w.prepare(ctx, i, mode, now)
	if err != nil {
		return err
	}
	claimed := false
	claim := func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE persona_world_state SET lease_until=$4::timestamptz+interval '3 minutes',lease_generation=$2,pending_catchup=$3
 WHERE persona_id=$1 AND lease_generation=$2::bigint-1 AND version=$5 AND status!='paused'
 AND EXISTS (SELECT FROM app_settings WHERE world_scheduler_state='active' AND last_user_active_at>$4::timestamptz-interval '14 days')`, r.id, r.Generation, r.Catchup, now, r.version)
		if err != nil || tag.RowsAffected() != 1 {
			return ErrUnavailable
		}
		claimed = true
		return nil
	}
	if len(r.prompt) > 4000 {
		r.Attempts = 3
		return pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
			if err := claim(tx); err != nil {
				return err
			}
			return r.finish(ctx, tx, i, now, world.Scene{}, world.ErrCodeContextOverflow)
		})
	}
	bounded, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	data, err := w.Client.GenerateWith(bounded, gemini.Request{Text: r.prompt, Call: store.Call{World: true, Catchup: r.Catchup, Persona: r.id, Model: w.Model, Reason: r.reason, Ref: r.Generation, Attempt: r.Attempts + 1}}, claim)
	if !claimed {
		return err
	}
	if err != nil && !errors.Is(err, gemini.ErrTemporary) && !errors.Is(err, gemini.ErrResponse) && !errors.Is(err, gemini.ErrConfig) {
		return err
	}
	var out world.Scene
	var code world.ErrorCode
	if err != nil || json.Unmarshal(data, &out) != nil || !out.Valid() {
		code = world.ErrCodeWorld
	}
	if !slices.Contains(r.tags, out.Tag) {
		out.Tag = ""
	}
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	saveErr := pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		var version int64
		if e := tx.QueryRow(ctx, "SELECT version FROM persona_world_state WHERE persona_id=$1 AND lease_generation=$2 FOR UPDATE", r.id, r.Generation).Scan(&version); e != nil {
			return ErrUnavailable
		}
		if version != r.version {
			code = world.ErrCodeWorldConflict
			r.version = version
		}
		return r.finish(ctx, tx, i, w.Clock(), out, code)
	})
	if saveErr != nil {
		return saveErr
	}
	if code != "" {
		return gemini.ErrResponse
	}
	return nil
}

func (r run) finish(ctx context.Context, tx pgx.Tx, i int, at time.Time, out world.Scene, code world.ErrorCode) error {
	t := r.Finish(at, i, code == "")
	var retry *time.Time
	if !t.Retry.IsZero() {
		retry = &t.Retry
	}
	tag, err := tx.Exec(ctx, `UPDATE persona_world_state SET lease_until=NULL,status=$3,attempt_count=$4,next_tick_at=$5,next_attempt_at=$6,pending_catchup=$7,last_error_code=nullif($8,'')
WHERE persona_id=$1 AND lease_generation=$2 AND lease_until>$9 AND status!='paused' AND version=$10`, r.id, r.Generation, t.Status, t.Attempts, t.Next, retry, t.Catchup, string(code), at, r.version)
	if err != nil || tag.RowsAffected() != 1 {
		return ErrUnavailable
	}
	if code != "" {
		return nil
	}
	_, err = tx.Exec(ctx, `UPDATE persona_world_state SET version=version+1,local_date=$2,current_status=$3,active_goal_note=$4,daily_anchors=$5 WHERE persona_id=$1`, r.id, r.date, out.Status, out.Goal, map[string]string{"meal_note": out.Daily.Meal, "commute_note": out.Daily.Commute, "small_detail": out.Daily.Detail})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary,photo_tag) VALUES($1,$2,$3,$4,$5,nullif($6,''))`, r.id, r.version+1, r.date, r.density, out.Episode, out.Tag)
	return err
}

func (w Worker) Run(ctx context.Context) {
	var ids Population
	for i, s := range w.Roster {
		ids[i] = s.PersonaID
	}
	ticks := time.NewTicker(time.Minute)
	defer ticks.Stop()
	for {
		if ids.Sync(ctx, w.Pool, w.Clock(), false) == nil {
			for i := range ids {
				if ctx.Err() != nil {
					return
				}
				if err := w.Tick(ctx, i, "regular"); !errors.Is(err, ErrUnavailable) {
					select {
					case <-time.After(time.Second):
					case <-ctx.Done():
						return
					}
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
		}
	}
}
