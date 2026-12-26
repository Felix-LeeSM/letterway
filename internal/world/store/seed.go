package store

import (
	"context"
	"errors"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SeedWorld(ctx context.Context, pool *pgxpool.Pool, now time.Time, sheets [16]persona.Sheet) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		seen := map[string]bool{}
		for i, s := range sheets {
			loc, err := time.LoadLocation(s.Profile.TimeZone)
			if err != nil || s.Profile.TimeZone == "" || s.PersonaID == "" || seen[s.PersonaID] {
				return errors.New("invalid seed roster")
			}
			seen[s.PersonaID] = true
			w := s.InitialWorldState
			a := w.DailyAnchors
			anchors := map[string]string{"meal_note": a.MealNote.Text, "commute_note": a.CommuteNote.Text, "small_detail": a.SmallDetail.Text}
			_, err = tx.Exec(ctx, `INSERT INTO persona_world_state
 (persona_id,local_date,current_status,active_goal_note,daily_anchors,next_tick_at)
 VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (persona_id) DO NOTHING`, s.PersonaID, now.In(loc).Format(time.DateOnly), w.CurrentStatus.Text, w.ActiveGoalNote.Text, anchors, world.NextSlot(now, i))
			if err != nil {
				return err
			}
		}
		return nil
	})
}
