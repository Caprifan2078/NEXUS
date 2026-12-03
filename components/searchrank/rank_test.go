package searchrank

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTerms(t *testing.T) {
	got, e := Terms("Ёлка ЕЛКА снег 007")
	if e != nil || strings.Join(got, "|") != "елка|снег|007" {
		t.Fatal(got, e)
	}
	for _, q := range []string{"", "!?", strings.Repeat("a", 1025), "a b c d e f g h i j k l m n o p q", string([]byte{255})} {
		if _, e := Terms(q); e == nil {
			t.Fatal("accepted invalid query")
		}
	}
}
func TestWordsOffsets(t *testing.T) {
	const s = "🙂 ЁЖ, snow! снегопад."
	var got []string
	Words(s, func(w string, a, b int) {
		if !utf8.ValidString(s[a:b]) {
			t.Fatal("invalid offset")
		}
		got = append(got, w)
	})
	if strings.Join(got, "|") != "еж|snow|снегопад" {
		t.Fatal(got)
	}
}
func TestBM25(t *testing.T) {
	base := BM25(1, 100, 100, 100, 10)
	want := math.Log(1 + 90.5/10.5)
	if math.Abs(base-want) > 1e-12 || BM25(2, 100, 100, 100, 10) <= base || BM25(1, 200, 100, 100, 10) >= base || BM25(1, 100, 100, 100, 50) >= base {
		t.Fatal(base, want)
	}
}
func TestSnippet(t *testing.T) {
	s := strings.Repeat("🙂", 300) + " ключ " + strings.Repeat("🙂", 300)
	got := Snippet(s, strings.Index(s, "ключ"))
	if !utf8.ValidString(got) || utf8.RuneCountInString(got) > 242 || !strings.Contains(got, "ключ") {
		t.Fatal(got)
	}
}

func TestSnippetOffsets(t *testing.T) {
	s := strings.Repeat("🙂", 300) + " ключ " + strings.Repeat("🙂", 300)
	for _, offset := range []int{-10, 0, 1, 79, 323, 1202, len(s)-1, len(s), len(s)+1, 1<<30} {
		got := Snippet(s, offset)
		if !utf8.ValidString(got) || utf8.RuneCountInString(got) > 242 {
			t.Fatalf("invalid snippet at %d", offset)
		}
	}
	for offset := -3; offset <= len(s)+3; offset++ {
		got := Snippet(s, offset)
		if !utf8.ValidString(got) || utf8.RuneCountInString(got) > 242 {
			t.Fatalf("invalid snippet at %d", offset)
		}
	}
	if got := Snippet("", -1); got != "" {
		t.Fatal(got)
	}
}
