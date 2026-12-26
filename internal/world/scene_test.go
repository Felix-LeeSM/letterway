package world

import (
	"strings"
	"testing"
)

func validScene() Scene {
	var s Scene
	s.Status = strings.Repeat("가", 25)
	s.Goal = strings.Repeat("나", 80)
	s.Episode = strings.Repeat("다", 180)
	s.Daily.Meal = strings.Repeat("라", 180)
	s.Daily.Commute = strings.Repeat("마", 180)
	s.Daily.Detail = strings.Repeat("바", 180)
	return s
}

func TestSceneValid(t *testing.T) {
	t.Parallel()
	ok := validScene()
	if !ok.Valid() {
		t.Fatal("expected valid boundary scene")
	}
	badStatus := ok
	badStatus.Status = strings.Repeat("가", 26)
	badGoal := ok
	badGoal.Goal = strings.Repeat("나", 81)
	badEpisode := ok
	badEpisode.Episode = strings.Repeat("다", 181)
	noHangul := ok
	noHangul.Daily.Meal = "rice"
	nul := ok
	nul.Daily.Detail = "노을\x00"
	for name, s := range map[string]Scene{
		"status overflow":  badStatus,
		"goal overflow":    badGoal,
		"episode overflow": badEpisode,
		"missing hangul":   noHangul,
		"nul byte":         nul,
	} {
		if s.Valid() {
			t.Errorf("%s: accepted invalid scene", name)
		}
	}
}

func TestDensityMix(t *testing.T) {
	t.Parallel()
	for seed := range 16 {
		seen := map[string]bool{}
		for slot := range 40 {
			seen[DensityForSlot(int64(slot), seed)] = true
		}
		if len(seen) != 3 {
			t.Errorf("seed %d missing density buckets: %v", seed, seen)
		}
	}
}

func TestAdminPauseTransition(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status   string
		hasRetry bool
		paused   bool
		want     string
		ok       bool
	}{
		{"ok", false, true, "paused", true},
		{"retrying", true, true, "paused", true},
		{"paused", false, false, "ok", true},
		{"paused", true, false, "retrying", true},
		{"paused", false, true, "", false},
		{"ok", false, false, "", false},
	}
	for _, tc := range cases {
		got, err := AdminPauseTransition(tc.status, tc.hasRetry, tc.paused)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("(%q,%v,%v): got (%q,%v)", tc.status, tc.hasRetry, tc.paused, got, err)
		}
	}
}
