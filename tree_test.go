package splay

import (
	"testing"
)

func TestNewTree(t *testing.T) {
	t.Parallel()

	T := NewTree(1)
	if T == nil {
		t.Fatal("Got nil tree")
	}
	if T.root == nil {
		t.Fatal("Got nil tree root")
	}

	if T.root.left != nil || T.root.right != nil {
		t.Fatal("L or R of root is not nil")
	}

	if T.root.parent != nil {
		t.Fatal("Root's parent is not nil")
	}
}

func TestInsert(t *testing.T) {
	t.Parallel()

	T := NewTree(1)
	T.Insert(2)
	if T.root.key != 2 {
		t.Fatalf("Inserted %d but root element has key %d", 2, T.root.key)
	}

	if T.root.left == nil || T.root.left.key != 1 {
		t.Fatalf("Wrong splay over first element")
	}

	if T.root.right != nil {
		t.Fatalf("Non-empty R node after insertion 1-2 with value %d", T.root.right.key)
	}
}

func TestSearch(t *testing.T) {
	t.Parallel()

	T := NewTree(1)
	T.Insert(2)
	T.Insert(3)
	T.Insert(3)
	T.Insert(10)
	T.Insert(101)
	T.Insert(60)
	T.Insert(35)
	T.Insert(47)

	lookup := Key(10)
	if n := T.Search(lookup); n.key != lookup {
		t.Fatalf("Searched element was %d but got %d", lookup, n.key)
	}

	if T.root.key != lookup {
		t.Fatalf("Root element is not equals to lookup element: %d", T.root.key)
	}

	if n := T.Search(1000000); n.key != 101 {
		t.Fatalf("Should return maximum key, but got %d", n.key)
	}

	if n := T.Search(-50); n.key != 1 {
		t.Fatalf("Should return minimum key, but got %d", n.key)
	}
}

func TestRemove(t *testing.T) {
	t.Parallel()

	T := NewTree(1)
	T.Insert(2)
	T.Insert(3)

	el := T.Remove(2)
	if el.key != 2 {
		t.Fatalf("Returned node is not equals to removed: %d", el.key)
	}

	// if el.left != nil || el.right != nil {
	// t.Fatal("Returned node has non-flushed L or R pointers")
	// }

	el = T.Search(2)
	if el == nil {
		t.Fatal("After removal Search of not existed element should return new root, not nil")
	}

	if el.key == 2 {
		t.Fatalf("Element was not properly removed: %+v", el)
	}
}

func TestRemoveMissingKey(t *testing.T) {
	t.Parallel()

	T := NewTree(10)
	T.Insert(20)
	T.Insert(30)

	if el := T.Remove(25); el != nil {
		t.Fatalf("Remove of a missing key returned node %d", el.key)
	}

	for _, k := range []Key{10, 20, 30} {
		if n := T.Search(k); n == nil || n.key != k {
			t.Fatalf("Key %d is gone after Remove of a missing key", k)
		}
	}
}

func TestRemoveFromEmptyTree(t *testing.T) {
	t.Parallel()

	T := NewTree(1)
	if el := T.Remove(1); el == nil || el.key != 1 {
		t.Fatal("Remove of the only key did not return it")
	}

	if el := T.Remove(1); el != nil {
		t.Fatalf("Remove from an empty tree returned node %d", el.key)
	}
}

func TestSplit(t *testing.T) {
	t.Parallel()

	T := new(Tree)
	L, R := T.Split(1)
	if L != nil || R != nil {
		t.Fatal("Left or Right subtree is not nil")
	}

	T = NewTree(1)
	T.Insert(2)
	T.Insert(3)

	L, R = T.Split(3)
	if L == nil {
		t.Fatal("Left subtree shouldn't be nil")
	} else if L.key != 2 {
		t.Fatalf("Left subtree root key should be %d but got %d", 2, L.key)
	}

	if R != nil {
		t.Fatalf("Left subtree should be nil, but got %+v", R)
	}

	T = NewTree(1)
	T.Insert(2)
	T.Insert(3)

	L, R = T.Split(2)
	if L == nil {
		t.Fatal("Left subtree shouldn't be nil")
	} else if L.key != 1 {
		t.Fatalf("Left subtree root key should be %d but got %d", 1, L.key)
	}

	if R == nil {
		t.Fatal("Right subtree shouldn't be nil")
	} else if R.key != 3 {
		t.Fatalf("Left subtree root key should be %d but got %d", 3, R.key)
	}
}

func TestMerge(t *testing.T) {
	var (
		L = newNode(nil, nil, 1)
		R *Node
	)

	T := Merge(L, R)
	if T != L {
		t.Fatalf("Merge with nil right subtree should return only left subtree, got %+v", T)
	}

	L = new(Node)
	R = newNode(nil, nil, 3)
	T = Merge(L, R)
	if T != R {
		t.Fatalf("Merge with nil left subtree should return only right subtree, got %+v", T)
	}

	L = newNode(nil, nil, 1)
	R = newNode(nil, nil, 3)
	T = Merge(L, R)
	if T.key != 3 {
		t.Fatalf("Root key should be %d but got %d", 3, T.key)
	}
	if T.left == nil {
		t.Fatal("Left child of returned root should be not nil")
	} else if T.left.key != 1 {
		t.Fatalf("Left child of returned root should be equal to %d but got %d", 1, T.left.key)
	}
}

func TestInsertKeepsOrder(t *testing.T) {
	t.Parallel()

	keys := []Key{50, 20, 80, 10, 30, 70, 90, 25, 35, 60, 75, 85, 95, 5, 15}
	T := NewTree(keys[0])
	for _, k := range keys[1:] {
		T.Insert(k)
	}
	var walk func(n *Node, lo, hi Key) int
	walk = func(n *Node, lo, hi Key) int {
		if n == nil {
			return 0
		}
		if n.key <= lo || n.key >= hi {
			t.Fatalf("Key %d breaks BST order in (%d, %d)", n.key, lo, hi)
		}
		for _, c := range []*Node{n.left, n.right} {
			if c != nil && c.parent != n {
				t.Fatalf("Child %d of %d has a wrong parent", c.key, n.key)
			}
		}
		return 1 + walk(n.left, lo, n.key) + walk(n.right, n.key, hi)
	}
	if T.root.parent != nil {
		t.Fatal("Root has a parent")
	}
	if got := walk(T.root, -1<<62, 1<<62); got != len(keys) {
		t.Fatalf("Tree holds %d keys, want %d", got, len(keys))
	}
}

func TestSplitMissingKey(t *testing.T) {
	t.Parallel()

	collect := func(n *Node) []Key {
		var keys []Key
		var walk func(n *Node)
		walk = func(n *Node) {
			if n == nil {
				return
			}
			walk(n.left)
			keys = append(keys, n.key)
			walk(n.right)
		}
		walk(n)
		return keys
	}

	for _, tc := range []struct {
		splitAt, lastInsert Key
	}{{25, 30}, {25, 20}, {5, 30}, {35, 10}} {
		T := NewTree(10)
		for _, k := range []Key{20, 30} {
			T.Insert(k)
		}
		T.Search(tc.lastInsert)

		L, R := T.Split(tc.splitAt)
		if L != nil && L.parent != nil || R != nil && R.parent != nil {
			t.Fatalf("Split(%d): subtree roots keep a parent", tc.splitAt)
		}
		left, right := collect(L), collect(R)
		for _, k := range left {
			if k >= tc.splitAt {
				t.Fatalf("Split(%d): key %d is in the left subtree", tc.splitAt, k)
			}
		}
		for _, k := range right {
			if k <= tc.splitAt {
				t.Fatalf("Split(%d): key %d is in the right subtree", tc.splitAt, k)
			}
		}
		if len(left)+len(right) != 3 {
			t.Fatalf("Split(%d): %d keys left, %d right, want 3 in total", tc.splitAt, len(left), len(right))
		}
	}
}

func TestSplitEmptiesTree(t *testing.T) {
	t.Parallel()

	for _, at := range []Key{20, 25} {
		T := NewTree(10)
		T.Insert(20)
		T.Insert(30)

		L, R := T.Split(at)
		if n := T.Search(10); n != nil {
			t.Fatalf("Split(%d): the tree still reaches key %d", at, n.key)
		}
		var count func(n *Node) int
		count = func(n *Node) int {
			if n == nil {
				return 0
			}
			return 1 + count(n.left) + count(n.right)
		}
		want := 3
		if at == 20 {
			want = 2
		}
		if got := count(L) + count(R); got != want {
			t.Fatalf("Split(%d): halves hold %d keys, want %d", at, got, want)
		}
	}
}
