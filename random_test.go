package splay

import (
	"maps"
	"math/rand"
	"slices"
	"testing"
)

func TestRandomOps(t *testing.T) {
	t.Parallel()

	r := rand.New(rand.NewSource(7))
	T := NewTree[int64](0)
	set := map[int64]bool{0: true}

	check := func(op int) {
		want := slices.Sorted(maps.Keys(set))
		if got := inorder(T); !slices.Equal(got, want) || T.Len() != len(want) {
			t.Fatalf("op %d: tree holds %v, want %v", op, got, want)
		}
		if got := slices.Collect(T.All()); !slices.Equal(got, want) {
			t.Fatalf("op %d: All yielded %v, want %v", op, got, want)
		}
		lo, okLo := T.Min()
		hi, okHi := T.Max()
		if len(want) == 0 && (okLo || okHi) || len(want) > 0 && (!okLo || !okHi || lo != want[0] || hi != want[len(want)-1]) {
			t.Fatalf("op %d: Min, Max = %d %t, %d %t over %d keys", op, lo, okLo, hi, okHi, len(want))
		}
	}

	for op := 0; op < 20000; op++ {
		k := int64(r.Intn(512))
		switch r.Intn(3) {
		case 0:
			if added := T.Insert(k); added == set[k] {
				t.Fatalf("op %d: Insert(%d) = %t, key present %t", op, k, added, set[k])
			}
			if T.nodes[T.root].key != k {
				t.Fatalf("op %d: Insert(%d) left key %d at the root", op, k, T.nodes[T.root].key)
			}
			set[k] = true
		case 1:
			if removed := T.Remove(k); removed != set[k] {
				t.Fatalf("op %d: Remove(%d) = %t, key present %t", op, k, removed, set[k])
			}
			delete(set, k)
		case 2:
			got, ok := T.Search(k)
			if ok != set[k] || ok && got != k {
				t.Fatalf("op %d: Search(%d) = %d, %t, key present %t", op, k, got, ok, set[k])
			}
			if !ok && len(set) > 0 {
				keys := slices.Sorted(maps.Keys(set))
				i, _ := slices.BinarySearch(keys, k)
				if (i == 0 || got != keys[i-1]) && (i == len(keys) || got != keys[i]) {
					t.Fatalf("op %d: Search(%d) missed and returned %d, want the predecessor or successor", op, k, got)
				}
			}
		}
		if op%64 == 0 {
			check(op)
		}
	}
	check(-1)
}
