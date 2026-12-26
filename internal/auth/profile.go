package auth

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

type Profile struct {
	Name      string   `json:"display_name"`
	Handle    string   `json:"handle"`
	City      string   `json:"city"`
	Bio       string   `json:"bio"`
	Interests []string `json:"interests"`
	Japanese  int      `json:"japanese_level"`
	English   int      `json:"english_level"`
}

var handlePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{1,32}$`)

func (p Profile) Valid() bool {
	if p.Japanese < 1 || p.Japanese > 3 || p.English < 1 || p.English > 3 || !handlePattern.MatchString(p.Handle) || len(p.Interests) > 20 {
		return false
	}
	if strings.TrimSpace(p.Name) == "" || utf8.RuneCountInString(p.Name) > 64 || utf8.RuneCountInString(p.City) > 100 || utf8.RuneCountInString(p.Bio) > 1000 || strings.ContainsRune(p.Name+p.City+p.Bio, 0) {
		return false
	}
	for _, v := range p.Interests {
		if strings.TrimSpace(v) == "" || utf8.RuneCountInString(v) > 40 || strings.ContainsRune(v, 0) {
			return false
		}
	}
	return true
}
