package searchrank

import "testing"

func TestTrigramNormalization(t *testing.T) {
	a, e := Trigrams("Ёж, идёт в лес. ЁЖ идёт в лес!", 10)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Trigrams("еж идет в лес", 10)
	if e != nil {
		t.Fatal(e)
	}
	shared, union := Overlap(a, b)
	if shared != 2 || union != 4 {
		t.Fatal(shared, union, a, b)
	}
	c, e := Trigrams("a b", 10)
	if e != nil || len(c) != 0 {
		t.Fatal(c, e)
	}
	if _, e = Trigrams("a b c d", 1); e == nil {
		t.Fatal("limit ignored")
	}
	if _, e = Trigrams("a b c", 0); e == nil {
		t.Fatal("invalid limit accepted")
	}
}
func TestTrigramOrderAndRepetition(t *testing.T) {
	a, _ := Trigrams("one two three four", 10)
	b, _ := Trigrams("four three two one", 10)
	s, u := Overlap(a, b)
	if s != 0 || u != 4 {
		t.Fatal(s, u)
	}
	c, e := Trigrams("x x x x x x", 1)
	if e != nil || len(c) != 1 {
		t.Fatal(c, e)
	}
	s, u = Overlap(c, c)
	if s != 1 || u != 1 {
		t.Fatal(s, u)
	}
}
