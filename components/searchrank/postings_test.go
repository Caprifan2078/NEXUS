package searchrank

import (
	"reflect"
	"testing"
)

func TestVisitAll(t *testing.T) {
	lists := [][]Posting{
		{{0, 1, 7}, {1, 2, 15}, {2, 4, 20}, {9, 8, 3}},
		{{1, 5, 2}, {9, 6, 9}},
		{{0, 2, 8}, {1, 3, 10}, {9, 1, 1}},
	}
	var ids, offsets []int
	var frequencies [][]int
	VisitAll(lists, func(doc int, counts []int, first int) {
		ids = append(ids, doc)
		offsets = append(offsets, first)
		frequencies = append(frequencies, append([]int(nil), counts...))
	})
	if !reflect.DeepEqual(ids, []int{1, 9}) || !reflect.DeepEqual(offsets, []int{2, 1}) || !reflect.DeepEqual(frequencies, [][]int{{2, 5, 3}, {8, 6, 1}}) {
		t.Fatal(ids, offsets, frequencies)
	}
	for _, empty := range [][][]Posting{nil, {{}, lists[0]}, {lists[0], {}}, {{{50, 1, 0}}, lists[0]}} {
		VisitAll(empty, func(int, []int, int) { t.Fatal("unexpected match") })
	}
}

func TestVisitAllSparse(t *testing.T) {
	all := make([]Posting, 100000)
	for i := range all {
		all[i] = Posting{i, 1, i}
	}
	few := []Posting{{1, 3, 0}, {99999, 4, 0}}
	var ids []int
	VisitAll([][]Posting{all, few}, func(doc int, counts []int, first int) {
		if counts[0] != 1 || first != 0 {
			t.Fatal(doc, counts, first)
		}
		ids = append(ids, doc)
	})
	if !reflect.DeepEqual(ids, []int{1, 99999}) {
		t.Fatal(ids)
	}
}
