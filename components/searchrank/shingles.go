package searchrank

import "errors"

// Trigrams returns the set of normalized consecutive three-word sequences.
// A NUL separator cannot occur inside a token returned by Words. Exact string
// keys avoid treating a hash collision as a matching sequence.
func Trigrams(text string, limit int) (map[string]struct{}, error) {
	if limit < 1 {
		return nil, errors.New("invalid shingle limit")
	}
	set := map[string]struct{}{}
	var a, b string
	count := 0
	overflow := false
	Words(text, func(w string, _, _ int) {
		if overflow {
			return
		}
		if count >= 2 {
			key := a + "\x00" + b + "\x00" + w
			if _, ok := set[key]; !ok && len(set) >= limit {
				overflow = true
				return
			}
			set[key] = struct{}{}
		}
		a, b = b, w
		if count < 2 {
			count++
		}
	})
	if overflow {
		return nil, errors.New("shingle limit exceeded")
	}
	return set, nil
}

// Overlap returns exact intersection and union cardinalities of two sets.
func Overlap(a, b map[string]struct{}) (shared, union int) {
	if len(a) > len(b) {
		a, b = b, a
	}
	for k := range a {
		if _, ok := b[k]; ok {
			shared++
		}
	}
	return shared, len(a) + len(b) - shared
}
