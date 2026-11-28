package splay

import (
	"math/rand"
	"testing"
)

func TestRandomOps(t *testing.T) {
	t.Parallel()

	r := rand.New(rand.NewSource(7))
	T := NewTree(0)
	set := map[Key]bool{0: true}

	check := func(op int) {
		var count int
		var walk func(n *Node, lo, hi Key)
		walk = func(n *Node, lo, hi Key) {
			if n == nil {
				return
			}
			if n.key <= lo || n.key >= hi {
				t.Fatalf("op %d: key %d breaks BST order in (%d, %d)", op, n.key, lo, hi)
			}
			if !set[n.key] {
				t.Fatalf("op %d: key %d is in the tree but was removed", op, n.key)
			}
			count++
			walk(n.left, lo, n.key)
			walk(n.right, n.key, hi)
		}
		walk(T.root, -1<<62, 1<<62)
		if count != len(set) {
			t.Fatalf("op %d: tree holds %d keys, want %d", op, count, len(set))
		}
	}

	for op := 0; op < 20000; op++ {
		k := Key(r.Intn(512))
		switch r.Intn(3) {
		case 0:
			if n := T.Insert(k); n.key != k || T.root != n {
				t.Fatalf("op %d: Insert(%d) returned %d, root %v", op, k, n.key, T.root)
			}
			set[k] = true
		case 1:
			n := T.Remove(k)
			if set[k] != (n != nil) {
				t.Fatalf("op %d: Remove(%d) = %v, key present %t", op, k, n, set[k])
			}
			if n != nil && n.key != k {
				t.Fatalf("op %d: Remove(%d) returned key %d", op, k, n.key)
			}
			delete(set, k)
		case 2:
			n := T.Search(k)
			if len(set) == 0 {
				if n != nil {
					t.Fatalf("op %d: Search(%d) on an empty tree returned %d", op, k, n.key)
				}
				continue
			}
			if set[k] != (n.key == k) {
				t.Fatalf("op %d: Search(%d) returned %d, key present %t", op, k, n.key, set[k])
			}
		}
		if op%64 == 0 {
			check(op)
		}
	}
	check(-1)
}
