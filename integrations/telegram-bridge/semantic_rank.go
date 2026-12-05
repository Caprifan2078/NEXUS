package main

import (
	"errors"
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

const semanticMaxCandidates = 16

type semanticHit struct {
	Index int     `json:"index"`
	Score float64 `json:"score"`
}

func semanticInput(question string, candidates []string) ([]string, error) {
	if len(candidates) < 1 || len(candidates) > semanticMaxCandidates {
		return nil, errors.New("invalid candidate count")
	}
	input := append([]string{question}, candidates...)
	total := 0
	for _, s := range input {
		if !utf8.ValidString(s) || strings.TrimSpace(s) == "" || strings.ContainsRune(s, 0) || utf8.RuneCountInString(s) > 1000 {
			return nil, errors.New("invalid semantic text")
		}
		total += len(s)
		if total > 48<<10 {
			return nil, errors.New("semantic text budget exceeded")
		}
	}
	return input, nil
}

// Rank by cosine similarity, not confidence. The first vector is the query.
// Scale before normalizing to avoid overflow and underflow on hostile vectors.
func semanticRank(vectors [][]float64, count int) ([]semanticHit, error) {
	if count < 1 || count > semanticMaxCandidates || len(vectors) != count+1 {
		return nil, errors.New("invalid embedding count")
	}
	dim := len(vectors[0])
	if dim < 1 || dim > 4096 {
		return nil, errors.New("invalid embedding dimension")
	}
	normalized := make([][]float64, len(vectors))
	for i, v := range vectors {
		if len(v) != dim {
			return nil, errors.New("inconsistent embedding dimension")
		}
		scale := 0.0
		for _, x := range v {
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return nil, errors.New("nonfinite embedding")
			}
			scale = math.Max(scale, math.Abs(x))
		}
		if scale == 0 {
			return nil, errors.New("zero embedding")
		}
		n := make([]float64, dim)
		sum := 0.0
		for j, x := range v {
			n[j] = x / scale
			sum += n[j] * n[j]
		}
		norm := math.Sqrt(sum)
		for j := range n {
			n[j] /= norm
		}
		normalized[i] = n
	}
	hits := make([]semanticHit, count)
	for i, v := range normalized[1:] {
		score := 0.0
		for j, x := range v {
			score += x * normalized[0][j]
		}
		hits[i] = semanticHit{i, math.Max(-1, math.Min(1, score))}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	return hits, nil
}
