package store

import (
	"fmt"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
)

func TestSeedWorld(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	now := time.Unix(0, 0)
	var sheets [16]persona.Sheet
	for i := range sheets {
		s := &sheets[i]
		s.PersonaID = fmt.Sprintf("p%02d", i)
		s.Profile.TimeZone = "America/New_York"
		s.InitialWorldState.CurrentStatus.Text = "준비"
	}
	if err := SeedWorld(ctx, p, now, sheets); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, "UPDATE persona_world_state SET current_status='유지' WHERE persona_id='p01'"); err != nil {
		t.Fatal(err)
	}
	if err := SeedWorld(ctx, p, now.Add(91*time.Hour), sheets); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := p.QueryRow(ctx, `SELECT count(*)=16 AND count(DISTINCT next_tick_at)=16
 AND min(next_tick_at)=to_timestamp(18900) AND max(next_tick_at)=to_timestamp(302400)
 AND bool_and(local_date='1969-12-31') AND count(*) FILTER(WHERE current_status='유지')=1 FROM persona_world_state`).Scan(&ok); err != nil || !ok {
		t.Fatal("seed changed", err)
	}
}
