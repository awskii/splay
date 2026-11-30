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
	T := NewTree(0)
	set := map[Key]bool{0: true}

	check := func(op int) {
		if got, want := inorder(T), slices.Sorted(maps.Keys(set)); !slices.Equal(got, want) || T.Len() != len(want) {
			t.Fatalf("op %d: tree holds %v, want %v", op, got, want)
		}
	}

	for op := 0; op < 20000; op++ {
		k := Key(r.Intn(512))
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
				pred, succ, hasPred, hasSucc := Key(0), Key(0), false, false
				for s := range set {
					if s < k && (!hasPred || s > pred) {
						pred, hasPred = s, true
					}
					if s > k && (!hasSucc || s < succ) {
						succ, hasSucc = s, true
					}
				}
				if !(hasPred && got == pred) && !(hasSucc && got == succ) {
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
