package searchrank

import (
	"errors"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

func fold(s string) string { return strings.ReplaceAll(strings.ToLower(s), "ё", "е") }

// Unicode whole words; no regular expressions or query execution.
func Words(s string, fn func(string, int, int)) {
	start := -1
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) {
			if start < 0 {
				start = i
			}
		} else if start >= 0 {
			fn(fold(s[start:i]), start, i)
			start = -1
		}
	}
	if start >= 0 {
		fn(fold(s[start:]), start, len(s))
	}
}
func Terms(q string) ([]string, error) {
	if !utf8.ValidString(q) || len(q) > 1024 {
		return nil, errors.New("invalid query length or encoding")
	}
	seen := map[string]bool{}
	terms := []string{}
	Words(q, func(w string, _, _ int) {
		if !seen[w] {
			seen[w] = true
			terms = append(terms, w)
		}
	})
	if len(terms) == 0 || len(terms) > 16 {
		return nil, errors.New("query must contain 1–16 distinct words")
	}
	return terms, nil
}
func Snippet(s string, start int) string {
	// Clamp external byte offsets and align to the start of a UTF-8 rune.
	if start < 0 {
		start = 0
	}
	if start > len(s) {
		start = len(s)
	}
	for start > 0 && start < len(s) && !utf8.RuneStart(s[start]) {
		start--
	}
	a := start
	for i := 0; i < 80 && a > 0; i++ {
		_, n := utf8.DecodeLastRuneInString(s[:a])
		a -= n
	}
	// Cap long matching tokens as well as context.
	b := a
	for i := 0; i < 240 && b < len(s); i++ {
		_, n := utf8.DecodeRuneInString(s[b:])
		b += n
	}
	v := strings.Join(strings.Fields(s[a:b]), " ")
	if a > 0 {
		v = "…" + v
	}
	if b < len(s) {
		v += "…"
	}
	return v
}

// BM25 returns the score contribution of one matching term. Inputs must be valid
// corpus statistics: 0 < frequency, 0 < documents, 0 < documentFrequency <= documents.
func BM25(frequency, length int, average float64, documents, documentFrequency int) float64 {
	tf := float64(frequency)
	idf := math.Log(1 + (float64(documents-documentFrequency)+0.5)/(float64(documentFrequency)+0.5))
	return idf * tf * 2.2 / (tf + 1.2*(0.25+0.75*float64(length)/average))
}
