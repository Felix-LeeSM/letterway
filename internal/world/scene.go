package world

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

type ErrorCode string

const (
	ErrCodeWorld           ErrorCode = "E_WORLD"
	ErrCodeWorldConflict   ErrorCode = "E_WORLD_CONFLICT"
	ErrCodeContextOverflow ErrorCode = "E_CONTEXT_OVERFLOW"
)

type Scene struct {
	Status  string `json:"current_status"`
	Goal    string `json:"active_goal_note"`
	Episode string `json:"episode_summary"`
	Tag     string `json:"photo_tag"`
	Daily   struct {
		Meal    string `json:"meal_note"`
		Commute string `json:"commute_note"`
		Detail  string `json:"small_detail"`
	} `json:"daily_anchors"`
}

func (s Scene) Valid() bool {
	limits := [...]int{25, 80, 180, 180, 180, 180}
	for i, v := range []string{s.Status, s.Goal, s.Episode, s.Daily.Meal, s.Daily.Commute, s.Daily.Detail} {
		if utf8.RuneCountInString(v) > limits[i] || strings.ContainsRune(v, 0) || strings.IndexFunc(v, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }) < 0 {
			return false
		}
	}
	return true
}

func DensityForSlot(slot int64, seed int) string {
	return Density(uint64((slot*37+int64(seed)*17)%100 + 100))
}

var ErrPauseNoOp = errors.New("pause state unchanged")

func AdminPauseTransition(currentStatus string, hasRetry, paused bool) (string, error) {
	if (currentStatus == "paused") == paused {
		return "", ErrPauseNoOp
	}
	if paused {
		return "paused", nil
	}
	if hasRetry {
		return "retrying", nil
	}
	return "ok", nil
}
