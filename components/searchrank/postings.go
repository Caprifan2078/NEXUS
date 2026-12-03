package searchrank

import "sort"

// Posting records a document ID, term frequency and first UTF-8 byte offset.
// A list must be strictly sorted by document ID; the index reader validates it.
type Posting struct {
	Doc   int `json:"d"`
	Count int `json:"n"`
	First int `json:"p"`
}

// VisitAll intersects sorted posting lists, beginning with the shortest list.
// Counts are in the original query order and valid only during the callback.
// The caller owns validation of document IDs, frequencies and byte offsets.
func VisitAll(lists [][]Posting, visit func(doc int, counts []int, first int)) {
	if len(lists) == 0 {
		return
	}
	shortest := 0
	for i, list := range lists {
		if len(list) == 0 {
			return
		}
		if len(list) < len(lists[shortest]) {
			shortest = i
		}
	}
	counts := make([]int, len(lists))
	for _, p := range lists[shortest] {
		first, match := p.First, true
		for i, list := range lists {
			j := sort.Search(len(list), func(j int) bool { return list[j].Doc >= p.Doc })
			if j == len(list) || list[j].Doc != p.Doc {
				match = false
				break
			}
			q := list[j]
			counts[i] = q.Count
			if q.First < first {
				first = q.First
			}
		}
		if match {
			visit(p.Doc, counts, first)
		}
	}
}
