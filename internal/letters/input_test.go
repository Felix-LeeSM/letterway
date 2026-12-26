package letters

import (
	"strings"
	"testing"
)

func TestInput(t *testing.T) {
	t.Parallel()
	full := strings.Repeat("🌏", 2000)
	for _, bad := range []Input{{}, {Text: " "}, {Text: full + "a"}, {Photos: 3}, {Photos: -1}, {Text: "\xff"}, {Text: "x\x00"}} {
		if bad.Valid() {
			t.Error("accepted invalid letter")
		}
	}
	if !(Input{Photos: 2}).Valid() {
		t.Fatal("photo only")
	}
	for _, tc := range []struct {
		in   []Input
		want int
	}{
		{[]Input{{full, 0}, {full, 0}, {full, 0}, {"x", 0}}, 3},
		{[]Input{{"", 2}, {"", 1}, {"", 2}, {"", 1}}, 2},
		{[]Input{{full, 2}, {full, 2}, {full, 0}}, 3},
	} {
		if n := Prefix(tc.in); n != tc.want {
			t.Error(n)
		}
	}
	p := Split("안녕! 오늘은 3.14야.\r\n\r\nいいね。次は？")
	if len(p) != 2 || p.At(1, 2) != "오늘은 3.14야." || p.At(2, 1) != "いいね。" || p.At(2, 2) != "次は？" || p.At(0, 1) != "" || p.At(2, 3) != "" {
		t.Fatal(p)
	}
}

func TestBudget(t *testing.T) {
	t.Parallel()
	initial := Window{History: 8, Episodes: 1, Moments: 1, Letters: 2}
	count := func(w Window) int { return w.History*1000 + w.Episodes*500 + w.Moments*250 + w.Letters*6000 }
	result, err := Fit(initial, false, count)
	if err != nil || result != (Window{Letters: 2}) {
		t.Fatal(result, err)
	}
	overflow := func(w Window) int { return count(w) + 1 }
	if got, err := Fit(initial, false, overflow); err != nil || got != (Window{Letters: 1}) {
		t.Fatal(got, err)
	}
	if _, err := Fit(initial, true, overflow); err == nil {
		t.Fatal("read batch split")
	}
	if _, err := Fit(initial, false, func(Window) int { return 12001 }); err == nil {
		t.Fatal("overflow")
	}
	if _, err := Fit(initial, false, func(Window) int { return -1 }); err == nil {
		t.Fatal("unknown cost")
	}
	if !CanMerge(4000, 2, 2000, 2) || CanMerge(4001, 2, 2000, 2) || CanMerge(4000, 3, 0, 2) || CanMerge(-1, 0, 1, 0) {
		t.Fatal("merge bounds")
	}
}

func TestQuotes(t *testing.T) {
	t.Parallel()
	for _, first := range []string{`"Hi!"`, `"Hi."`, "「そう？」", "“Sure!”"} {
		p := Split(first + " Next.")
		if p.At(1, 1) != first || p.At(1, 2) != "Next." || p.At(1, 3) != "" {
			t.Error(p)
		}
	}
	w, err := Fit(Window{History: 1, Episodes: 1, Moments: 1, Letters: 1}, false, func(w Window) int { return 11998 + w.History + w.Moments + w.Episodes })
	if err != nil || w != (Window{Episodes: 1, Moments: 1, Letters: 1}) {
		t.Fatal(w, err)
	}
}
