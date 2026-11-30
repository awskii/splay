package splay

import (
	"cmp"
	"math"
	"slices"
	"testing"
)

func inorder[K cmp.Ordered](t *Tree[K]) []K {
	var keys []K
	var walk func(i int32)
	walk = func(i int32) {
		if i == 0 {
			return
		}
		walk(t.nodes[i].left)
		keys = append(keys, t.nodes[i].key)
		walk(t.nodes[i].right)
	}
	walk(t.root)
	return keys
}

func TestZeroTree(t *testing.T) {
	t.Parallel()

	var T Tree[int64]
	if _, ok := T.Search(1); ok || T.Remove(1) || T.Len() != 0 {
		t.Fatal("zero Tree is not empty")
	}
	if !T.Insert(1) || T.Len() != 1 {
		t.Fatal("Insert into a zero Tree failed")
	}
	if k, ok := T.Search(1); !ok || k != 1 {
		t.Fatalf("Search(1) = %d, %t", k, ok)
	}
}

func TestSearchReturnsPathKey(t *testing.T) {
	t.Parallel()

	T := treeOf([]int64{1, 2, 3, 3, 10, 101, 60, 35, 47})
	if k, ok := T.Search(10); !ok || k != 10 || T.nodes[T.root].key != 10 {
		t.Fatalf("Search(10) = %d, %t, root %d", k, ok, T.nodes[T.root].key)
	}
	if k, ok := T.Search(1000000); ok || k != 101 {
		t.Fatalf("Search above the maximum = %d, %t, want 101, false", k, ok)
	}
	if k, ok := T.Search(-50); ok || k != 1 {
		t.Fatalf("Search below the minimum = %d, %t, want 1, false", k, ok)
	}
	if T.Len() != 8 {
		t.Fatalf("Len = %d, want 8", T.Len())
	}
}

func TestRemove(t *testing.T) {
	t.Parallel()

	T := treeOf([]int64{10, 20, 30})
	if T.Remove(25) {
		t.Fatal("Remove of a missing key returned true")
	}
	if got := inorder(T); len(got) != 3 {
		t.Fatalf("Remove of a missing key changed the tree: %v", got)
	}
	for _, k := range []int64{20, 10, 30} {
		if !T.Remove(k) {
			t.Fatalf("Remove(%d) returned false", k)
		}
		if _, ok := T.Search(k); ok {
			t.Fatalf("key %d is still found after Remove", k)
		}
	}
	if T.Len() != 0 || T.root != 0 || T.Remove(10) {
		t.Fatalf("tree is not empty after removing every key: len %d", T.Len())
	}
}

func TestInsertPresentKey(t *testing.T) {
	T := treeOf([]int64{10, 20, 30})
	if T.Insert(10) || T.Len() != 3 {
		t.Fatal("Insert of a present key below the root added a node")
	}
	if allocs := testing.AllocsPerRun(100, func() { T.Insert(10); T.Insert(30) }); allocs != 0 {
		t.Fatalf("Insert of present keys allocated %.0f times", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() { T.Search(20); T.Search(25); T.Remove(20); T.Insert(20) }); allocs != 0 {
		t.Fatalf("Search, Remove and Insert into a reused node allocated %.0f times", allocs)
	}
}

func TestFreeListReuse(t *testing.T) {
	t.Parallel()

	T := treeOf([]int64{1, 2, 3, 4})
	n := len(T.nodes)
	T.Remove(2)
	T.Remove(4)
	T.Insert(7)
	T.Insert(8)
	if len(T.nodes) != n {
		t.Fatalf("arena grew from %d to %d instead of reusing removed nodes", n, len(T.nodes))
	}
	if got := inorder(T); len(got) != 4 || got[0] != 1 || got[1] != 3 || got[2] != 7 || got[3] != 8 {
		t.Fatalf("tree holds %v, want [1 3 7 8]", got)
	}
}

func TestInsertAfterEmptying(t *testing.T) {
	t.Parallel()

	T := treeOf([]int64{5, 1, 9, 3, 7})
	for _, k := range []int64{3, 9, 1, 7, 5} {
		T.Remove(k)
	}
	_, okMin := T.Min()
	_, okMax := T.Max()
	if okMin || okMax || len(slices.Collect(T.All())) != 0 {
		t.Fatal("Min, Max or All found a key in an emptied tree")
	}
	T.Insert(4)
	if got := inorder(T); len(got) != 1 || got[0] != 4 || T.Len() != 1 {
		t.Fatalf("tree holds %v after emptying and one insert, want [4]", got)
	}
}

func TestMinMaxAll(t *testing.T) {
	t.Parallel()

	var T Tree[int64]
	if _, ok := T.Min(); ok {
		t.Fatal("Min of an empty tree returned true")
	}
	if _, ok := T.Max(); ok {
		t.Fatal("Max of an empty tree returned true")
	}
	for range T.All() {
		t.Fatal("All of an empty tree yielded a key")
	}

	T = *treeOf(sequentialKeys(1, 100))
	if k, ok := T.Min(); !ok || k != 1 || T.nodes[T.root].key != 1 {
		t.Fatalf("Min = %d, %t, root %d", k, ok, T.nodes[T.root].key)
	}
	if k, ok := T.Max(); !ok || k != 100 || T.nodes[T.root].key != 100 {
		t.Fatalf("Max = %d, %t, root %d", k, ok, T.nodes[T.root].key)
	}
	nodes, root := slices.Clone(T.nodes), T.root
	for range T.All() {
	}
	var got []int64
	for k := range T.All() {
		if k > 3 {
			break
		}
		got = append(got, k)
	}
	if !slices.Equal(got, []int64{1, 2, 3}) {
		t.Fatalf("All with an early break yielded %v, want [1 2 3]", got)
	}
	if !slices.Equal(T.nodes, nodes) || T.root != root {
		t.Fatal("All changed the tree")
	}
}

func TestFloatKeys(t *testing.T) {
	t.Parallel()

	nan, inf := math.NaN(), math.Inf(1)
	var T Tree[float64]
	for _, k := range []float64{1, nan, -inf, 0, inf, nan, math.Copysign(0, -1), -2} {
		T.Insert(k)
	}
	want := []float64{nan, -inf, -2, 0, 1, inf}
	if got := slices.Collect(T.All()); slices.Compare(got, want) != 0 || T.Len() != len(want) {
		t.Fatalf("tree holds %v, len %d, want %v", got, T.Len(), want)
	}
	if got := inorder(&T); slices.Compare(got, want) != 0 {
		t.Fatalf("tree order is %v, want %v", got, want)
	}
	if k, ok := T.Search(nan); !ok || !math.IsNaN(k) {
		t.Fatalf("Search(NaN) = %v, %t", k, ok)
	}
	if k, ok := T.Min(); !ok || !math.IsNaN(k) {
		t.Fatalf("Min = %v, %t, want NaN", k, ok)
	}
	if !T.Remove(nan) || T.Remove(nan) || T.Len() != len(want)-1 {
		t.Fatal("Remove(NaN) did not remove exactly one key")
	}
	if k, ok := T.Search(1); !ok || k != 1 {
		t.Fatalf("Search(1) = %v, %t after Remove(NaN)", k, ok)
	}
}
