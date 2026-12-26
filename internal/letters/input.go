package letters

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxInputRunes  = 2000
	MaxInputPhotos = 2
	MaxBatchRunes  = 6000
	MaxBatchPhotos = 4
)

type Input struct {
	Text   string
	Photos int
}

func (l Input) Valid() bool {
	return l.Photos >= 0 && l.Photos <= MaxInputPhotos && (l.Photos > 0 || strings.TrimSpace(l.Text) != "") && utf8.ValidString(l.Text) && !strings.ContainsRune(l.Text, 0) && utf8.RuneCountInString(l.Text) <= MaxInputRunes
}

func CanMerge(existingRunes, existingPhotos, incomingRunes, incomingPhotos int) bool {
	if min(existingRunes, existingPhotos, incomingRunes, incomingPhotos) < 0 {
		return false
	}
	return existingRunes+incomingRunes <= MaxBatchRunes && existingPhotos+incomingPhotos <= MaxBatchPhotos
}

// Prefix consumes letters in ascending thread sequence.
func Prefix(pending []Input) int {
	chars, photos := 0, 0
	for i, l := range pending {
		runes := utf8.RuneCountInString(l.Text)
		if !l.Valid() || !CanMerge(chars, photos, runes, l.Photos) {
			return i
		}
		chars += runes
		photos += l.Photos
	}
	return len(pending)
}

type Paragraphs [][]string

func (p Paragraphs) At(paragraph, sentence int) string {
	if paragraph < 1 || paragraph > len(p) || sentence < 1 || sentence > len(p[paragraph-1]) {
		return ""
	}
	return p[paragraph-1][sentence-1]
}

func Split(text string) Paragraphs {
	result := Paragraphs{}
	var paragraph []string
	flush := func() {
		if len(paragraph) > 0 {
			result = append(result, paragraph)
			paragraph = nil
		}
	}
	for line := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		chars := []rune(line)
		start := 0
		for i := 0; i < len(chars); i++ {
			c := chars[i]
			if i+1 < len(chars) {
				if !strings.ContainsRune("。！？!?.", c) {
					continue
				}
				for i+1 < len(chars) && strings.ContainsRune(`。！？!?.」』”’"'`, chars[i+1]) {
					i++
				}
				if c == '.' && i+1 < len(chars) && !unicode.IsSpace(chars[i+1]) {
					continue
				}
			}
			sentence := strings.TrimSpace(string(chars[start : i+1]))
			if sentence != "" {
				paragraph = append(paragraph, sentence)
			}
			start = i + 1
		}
	}
	flush()
	return result
}

type Window struct {
	History, Episodes, Moments, Letters int
}

var ErrOverflow = errors.New(string(ErrCodeContextOverflow))

// Count the complete rendered input, keeping optional suffixes and a letter prefix.
func Fit(w Window, read bool, count func(Window) int) (Window, error) {
	if min(w.History, w.Episodes, w.Moments) < 0 || w.Letters < 1 || count == nil {
		return Window{}, ErrOverflow
	}
	w.History = min(8, w.History)
	for {
		cost := count(w)
		if cost < 0 {
			return Window{}, ErrOverflow
		}
		if cost <= 12000 {
			return w, nil
		}
		switch {
		case w.History > 0:
			w.History--
		case w.Episodes > 0:
			w.Episodes--
		case w.Moments > 0:
			w.Moments--
		case !read && w.Letters > 1:
			w.Letters--
		default:
			return Window{}, ErrOverflow
		}
	}
}
