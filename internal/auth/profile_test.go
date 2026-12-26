package auth

import (
	"strings"
	"testing"
)

func TestProfileValid(t *testing.T) {
	t.Parallel()
	for j := 0; j <= 4; j++ {
		for e := 0; e <= 4; e++ {
			p := Profile{Name: "테스트", Handle: "test_1", Japanese: j, English: e}
			if p.Valid() != (j > 0 && j < 4 && e > 0 && e < 4) {
				t.Errorf("levels (%d,%d): got %v", j, e, p.Valid())
			}
		}
	}
	cases := []struct {
		name string
		p    Profile
		want bool
	}{
		{"valid full", Profile{Name: "하나", Handle: "hana_01", City: "서울", Bio: "안녕", Interests: []string{"영화"}, Japanese: 2, English: 3}, true},
		{"blank name", Profile{Name: "   ", Handle: "hana", Japanese: 1, English: 1}, false},
		{"long name", Profile{Name: strings.Repeat("가", 65), Handle: "hana", Japanese: 1, English: 1}, false},
		{"bad handle", Profile{Name: "하나", Handle: "hana-01", Japanese: 1, English: 1}, false},
		{"too many interests", Profile{Name: "하나", Handle: "hana", Interests: make([]string, 21), Japanese: 1, English: 1}, false},
		{"nul bio", Profile{Name: "하나", Handle: "hana", Bio: "a\x00b", Japanese: 1, English: 1}, false},
		{"blank interest", Profile{Name: "하나", Handle: "hana", Interests: []string{" "}, Japanese: 1, English: 1}, false},
		{"long interest", Profile{Name: "하나", Handle: "hana", Interests: []string{strings.Repeat("a", 41)}, Japanese: 1, English: 1}, false},
	}
	for _, tc := range cases {
		if got := tc.p.Valid(); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
