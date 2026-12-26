package letters

import "errors"

type ErrorCode string

const (
	ErrCodeContextOverflow ErrorCode = "E_CONTEXT_OVERFLOW"
	ErrCodeGeneration      ErrorCode = "E_GENERATION"
	ErrCodeDelivery        ErrorCode = "E_DELIVERY"
)

type Progress string

const (
	ProgressEmpty     Progress = "empty"
	ProgressSending   Progress = "sending"
	ProgressScheduled Progress = "scheduled"
	ProgressDelayed   Progress = "delayed"
	ProgressDelivered Progress = "delivered"
)

func JobProgress(status string, attempts int) Progress {
	switch status {
	case "scheduled":
		return ProgressScheduled
	case "failed_hold", "budget_hold":
		return ProgressDelayed
	case "":
		return ProgressDelivered
	default:
		if attempts > 0 {
			return ProgressDelayed
		}
		return ProgressSending
	}
}

type FailureKind int

const (
	FailureGeneration FailureKind = iota
	FailureBudget
	FailureOverflow
)

type FailureDecision struct {
	Status       string
	ErrorCode    ErrorCode
	Attempt      int
	DelayMinutes int
	Notify       bool
}

func DecideFailure(currentAttempt int, kind FailureKind) FailureDecision {
	d := FailureDecision{
		Status:       "queued",
		ErrorCode:    ErrCodeGeneration,
		Attempt:      currentAttempt + 1,
		DelayMinutes: 120,
	}
	switch kind {
	case FailureBudget:
		d.Status = "budget_hold"
		d.ErrorCode = ""
		d.Attempt = currentAttempt
	case FailureOverflow:
		d.Status = "failed_hold"
		d.ErrorCode = ErrCodeContextOverflow
	default:
		switch {
		case d.Attempt >= 5:
			d.Status = "failed_hold"
		case d.Attempt == 1:
			d.DelayMinutes = 5
		case d.Attempt == 2:
			d.DelayMinutes = 30
		}
	}
	d.Notify = d.Status == "failed_hold" || d.Status == "budget_hold" || d.Attempt == 1
	return d
}

var ErrInvalidTransition = errors.New("invalid reply job transition")

func AdminJobTransition(currentStatus, action string) (nextStatus string, requeue bool, err error) {
	if currentStatus != "failed_hold" && currentStatus != "budget_hold" {
		return "", false, ErrInvalidTransition
	}
	switch action {
	case "retry":
		return "queued", false, nil
	case "abandon":
		return "abandoned", true, nil
	default:
		return "", false, ErrInvalidTransition
	}
}
