package letters

import "testing"

func TestJobProgress(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status   string
		attempts int
		want     Progress
	}{
		{"", 0, ProgressDelivered},
		{"queued", 0, ProgressSending},
		{"generating", 0, ProgressSending},
		{"queued", 1, ProgressDelayed},
		{"generating", 2, ProgressDelayed},
		{"scheduled", 0, ProgressScheduled},
		{"scheduled", 3, ProgressScheduled},
		{"failed_hold", 0, ProgressDelayed},
		{"budget_hold", 0, ProgressDelayed},
	}
	for _, tc := range cases {
		if got := JobProgress(tc.status, tc.attempts); got != tc.want {
			t.Errorf("JobProgress(%q,%d) = %q, want %q", tc.status, tc.attempts, got, tc.want)
		}
	}
}

func TestDecideFailure(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		attempt int
		kind    FailureKind
		want    FailureDecision
	}{
		{"first gen error", 0, FailureGeneration, FailureDecision{"queued", ErrCodeGeneration, 1, 5, true}},
		{"second gen error", 1, FailureGeneration, FailureDecision{"queued", ErrCodeGeneration, 2, 30, false}},
		{"third gen error", 2, FailureGeneration, FailureDecision{"queued", ErrCodeGeneration, 3, 120, false}},
		{"fourth gen error", 3, FailureGeneration, FailureDecision{"queued", ErrCodeGeneration, 4, 120, false}},
		{"fifth gen error", 4, FailureGeneration, FailureDecision{"failed_hold", ErrCodeGeneration, 5, 120, true}},
		{"budget hold keeps attempt", 2, FailureBudget, FailureDecision{"budget_hold", "", 2, 120, true}},
		{"overflow holds immediately", 0, FailureOverflow, FailureDecision{"failed_hold", ErrCodeContextOverflow, 1, 120, true}},
	}
	for _, tc := range cases {
		if got := DecideFailure(tc.attempt, tc.kind); got != tc.want {
			t.Errorf("%s: got %+v want %+v", tc.name, got, tc.want)
		}
	}
}

func TestAdminJobTransition(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status  string
		action  string
		next    string
		requeue bool
		ok      bool
	}{
		{"failed_hold", "retry", "queued", false, true},
		{"budget_hold", "retry", "queued", false, true},
		{"failed_hold", "abandon", "abandoned", true, true},
		{"budget_hold", "abandon", "abandoned", true, true},
		{"queued", "retry", "", false, false},
		{"scheduled", "abandon", "", false, false},
		{"failed_hold", "unknown", "", false, false},
	}
	for _, tc := range cases {
		next, requeue, err := AdminJobTransition(tc.status, tc.action)
		if (err == nil) != tc.ok || next != tc.next || requeue != tc.requeue {
			t.Errorf("(%q,%q): got (%q,%v,%v)", tc.status, tc.action, next, requeue, err)
		}
	}
}
