package budget

import "testing"

func TestLimits(t *testing.T) {
	t.Parallel()
	rates := Rates{"a": {Input: 100000, Output: 100000, Thinking: 100000, Cap: 100}}
	if n, err := rates["a"].Maximum(false, 2); err != nil || n != 1825 {
		t.Fatal(n, err)
	}
	if n, err := rates["a"].Maximum(true, 0); err != nil || n != 490 {
		t.Fatal(n, err)
	}
	if _, err := rates["a"].Maximum(false, 5); err == nil {
		t.Fatal("excess photos")
	}
	if _, err := rates["a"].Cost(Usage{Input: -1}); err == nil {
		t.Fatal("negative")
	}
	pending := []Waiting{{ID: 1, Status: "failed_hold"}, {ID: 2, Status: "budget_hold", Photos: 2}, {ID: 3, Status: "budget_hold", Photos: 4}}
	for i := range pending {
		pending[i].Model = "a"
	}
	chosen := rates.Resume(1825, pending)
	if len(chosen) != 1 || chosen[0] != 2 {
		t.Fatal(chosen)
	}
	if rates.Allows(2723, "a", true, 0) || !rates.Allows(2724, "a", true, 0) {
		t.Fatal("world reserve")
	}
	helium := Price{Input: 750000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "low"}
	if n, err := helium.Maximum(false, 2); err != nil || n != 27432 {
		t.Fatal("helium reply max", n, err)
	}
	if n, err := helium.Maximum(true, 0); err != nil || n != 13680 {
		t.Fatal("helium world max", n, err)
	}
	if _, err := (Price{Input: 750000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "ultra"}).Maximum(false, 0); err == nil {
		t.Fatal("invalid thinking level accepted")
	}
	if _, err := (Price{Input: 750000, Output: 3750000, Thinking: 1000000, Cap: 2048, Level: "low"}).Maximum(false, 0); err == nil {
		t.Fatal("mismatched thinking/output rate accepted for thinkingLevel")
	}
}

func TestValidateSettings(t *testing.T) {
	t.Parallel()
	limit := int64(100)
	neg := int64(-1)
	paused := true
	active := false
	cases := []struct {
		name   string
		limit  *int64
		models []string
		paused *bool
		want   bool
	}{
		{"paused empty", &limit, []string{}, &paused, true},
		{"active matching model", &limit, []string{"gemini-test"}, &active, true},
		{"nil limit", nil, []string{}, &paused, false},
		{"nil paused", &limit, []string{}, nil, false},
		{"nil models", &limit, nil, &paused, false},
		{"negative limit", &neg, []string{}, &paused, false},
		{"active without model", &limit, []string{}, &active, false},
		{"unknown model", &limit, []string{"other"}, &active, false},
		{"empty model entry", &limit, []string{""}, &paused, false},
		{"multiple models", &limit, []string{"gemini-test", "other"}, &active, false},
	}
	for _, tc := range cases {
		got, err := ValidateSettings(tc.limit, tc.models, tc.paused, "gemini-test")
		if (err == nil) != tc.want {
			t.Errorf("%s: err=%v wantOK=%v", tc.name, err, tc.want)
		}
		if tc.want && len(tc.models) > 0 {
			tc.models[0] = "mutated"
			if got.Models[0] != "gemini-test" {
				t.Errorf("%s: returned slice aliased caller input", tc.name)
			}
		}
	}
}
