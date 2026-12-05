package main

import (
	"math"
	"strings"
	"testing"
)

func TestSemanticRank(t *testing.T) {
	hits, err := semanticRank([][]float64{{1, 0}, {0, 1}, {5, 0}, {-1, 0}, {2, 0}}, 4)
	if err != nil || len(hits) != 4 || hits[0].Index != 1 || hits[1].Index != 3 || hits[2].Score != 0 || hits[3].Score != -1 {
		t.Fatal(hits, err)
	}
	for _, x := range []float64{math.MaxFloat64, math.SmallestNonzeroFloat64} {
		hits, err = semanticRank([][]float64{{x, x}, {x, x}}, 1)
		if err != nil || math.Abs(hits[0].Score-1) > 1e-12 {
			t.Fatal(hits, err)
		}
	}
	for _, v := range [][][]float64{nil, {{1}}, {{1}, {1, 2}}, {{0}, {1}}, {{1}, {0}}, {{math.NaN()}, {1}}, {{1}, {math.Inf(1)}}, {make([]float64, 4097), make([]float64, 4097)}} {
		if _, err := semanticRank(v, 1); err == nil {
			t.Fatal("accepted invalid vectors")
		}
	}
	vectors := make([][]float64, 17)
	for i := range vectors {
		vectors[i] = make([]float64, 4096)
		vectors[i][i] = 1
	}
	hits, err = semanticRank(vectors, 16)
	if err != nil || len(hits) != 16 {
		t.Fatal(err)
	}
	for i, h := range hits {
		if h.Index != i || h.Score != 0 {
			t.Fatal(h)
		}
	}
}

func TestSemanticInput(t *testing.T) {
	input, err := semanticInput("Вопрос", []string{"Ответ", "🌍"})
	if err != nil || len(input) != 3 || input[0] != "Вопрос" {
		t.Fatal(input, err)
	}
	for _, q := range []string{"", " ", "\x00", "\xff", strings.Repeat("я", 1001)} {
		if _, err := semanticInput(q, []string{"text"}); err == nil {
			t.Fatal("accepted invalid question")
		}
	}
	for _, texts := range [][]string{nil, {""}, make([]string, 17), {strings.Repeat("🌍", 1001)}} {
		if _, err := semanticInput("q", texts); err == nil {
			t.Fatal("accepted invalid candidates")
		}
	}
	big := make([]string, 16)
	for i := range big {
		big[i] = strings.Repeat("🌍", 1000)
	}
	if _, err := semanticInput("q", big); err == nil {
		t.Fatal("accepted oversized batch")
	}
}
