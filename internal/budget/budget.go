package budget

import "errors"

type ErrorCode string

const (
	ErrCodeBudget  ErrorCode = "E_BUDGET"
	ErrCodeTimeout ErrorCode = "E_TIMEOUT"
)

var (
	ErrLimit           = errors.New("budget unavailable")
	ErrInvalidSettings = errors.New("invalid budget settings")
)

type Settings struct {
	Limit  int64
	Models []string
	Paused bool
}

func ValidateSettings(limit *int64, models []string, paused *bool, activeModel string) (Settings, error) {
	if limit == nil || paused == nil || models == nil || *limit < 0 || len(models) > 1 {
		return Settings{}, ErrInvalidSettings
	}
	if len(models) == 1 && (models[0] == "" || models[0] != activeModel) {
		return Settings{}, ErrInvalidSettings
	}
	if !*paused && len(models) == 0 {
		return Settings{}, ErrInvalidSettings
	}
	copied := make([]string, len(models))
	copy(copied, models)
	return Settings{Limit: *limit, Models: copied, Paused: *paused}, nil
}

// Rates are microdollars per million tokens; Level selects Gemini 4 thinkingLevel with combined maxOutputTokens.
type Price struct {
	Input, Output, Thinking, Cap int64
	Level                        string
}

const PhotoInputTokens = 2048

type Rates map[string]Price
type Usage struct{ Input, Output, Thinking int64 }

func validLevel(level string) bool {
	switch level {
	case "", "minimal", "low", "medium", "high", "xhigh":
		return true
	default:
		return false
	}
}

func (p Price) Cost(u Usage) (int64, error) {
	if !validLevel(p.Level) || p.Level != "" && p.Thinking != p.Output ||
		min(p.Input, p.Output) <= 0 || p.Thinking < 0 || p.Cap < 0 || p.Cap > 1000000 || p.Cap > 0 && p.Thinking == 0 || max(p.Input, p.Output, p.Thinking) > 10000000000 ||
		min(u.Input, u.Output, u.Thinking) < 0 || max(u.Input, u.Output, u.Thinking) > 100000000 {
		return 0, ErrLimit
	}
	return (p.Input*u.Input + p.Output*u.Output + p.Thinking*u.Thinking + 999999) / 1000000, nil
}

func (p Price) Maximum(world bool, photos int) (int64, error) {
	if photos < 0 || photos > 4 || world && photos != 0 {
		return 0, ErrLimit
	}
	if world {
		return p.Cost(Usage{4000, 800, p.Cap})
	}
	return p.Cost(Usage{12000 + PhotoInputTokens*int64(photos), 2048, p.Cap})
}

func (r Rates) Allows(available int64, model string, world bool, photos int) bool {
	cost, err := r[model].Maximum(world, photos)
	if err != nil || available < cost {
		return false
	}
	if world {
		for _, p := range r {
			reserve, err := p.Maximum(false, 4)
			if err != nil || available-cost < reserve {
				return false
			}
		}
	}
	return true
}

type Waiting struct {
	ID            int64
	Status, Model string
	Photos        int
}

// Photos is the count selected by the same context fit used at reservation.
func (r Rates) Resume(available int64, pending []Waiting) []int64 {
	var ids []int64
	for _, job := range pending {
		if job.Status != "budget_hold" || !r.Allows(available, job.Model, false, job.Photos) {
			continue
		}
		cost, _ := r[job.Model].Maximum(false, job.Photos)
		available -= cost
		ids = append(ids, job.ID)
	}
	return ids
}
