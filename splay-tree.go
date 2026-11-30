// package splay_tree
package splay

import (
	"cmp"
	"iter"
	"math"
)

type Tree[K cmp.Ordered] struct {
	nodes []node[K]
	root  int32
	free  int32
	size  int
}

func NewTree[K cmp.Ordered](key K) *Tree[K] {
	t := &Tree[K]{}
	t.Insert(key)
	return t
}

func (t *Tree[K]) Len() int {
	return t.size
}

func (t *Tree[K]) Insert(key K) bool {
	if t.root == 0 {
		t.root = t.alloc(key)
		return true
	}
	t.splay(key)
	x := t.root
	c := cmp.Compare(key, t.nodes[x].key)
	if c == 0 {
		return false
	}
	i := t.alloc(key)
	n := t.nodes
	if c < 0 {
		n[i].left, n[i].right, n[x].left = n[x].left, x, 0
	} else {
		n[i].right, n[i].left, n[x].right = n[x].right, x, 0
	}
	t.root = i
	return true
}

func (t *Tree[K]) Remove(key K) bool {
	if t.root == 0 {
		return false
	}
	t.splay(key)
	n := t.nodes
	x := t.root
	if cmp.Compare(n[x].key, key) != 0 {
		return false
	}
	if n[x].left == 0 {
		t.root = n[x].right
	} else {
		r := n[x].right
		t.root = n[x].left
		t.splay(key)
		n[t.root].right = r
	}
	n[x] = node[K]{left: t.free}
	t.free = x
	t.size--
	return true
}

func (t *Tree[K]) Search(key K) (K, bool) {
	if t.root == 0 {
		var zero K
		return zero, false
	}
	t.splay(key)
	k := t.nodes[t.root].key
	return k, cmp.Compare(k, key) == 0
}

func (t *Tree[K]) Min() (K, bool) {
	if t.root == 0 {
		var zero K
		return zero, false
	}
	x := t.root
	for t.nodes[x].left != 0 {
		x = t.nodes[x].left
	}
	t.splay(t.nodes[x].key)
	return t.nodes[x].key, true
}

func (t *Tree[K]) Max() (K, bool) {
	if t.root == 0 {
		var zero K
		return zero, false
	}
	x := t.root
	for t.nodes[x].right != 0 {
		x = t.nodes[x].right
	}
	t.splay(t.nodes[x].key)
	return t.nodes[x].key, true
}

func (t *Tree[K]) All() iter.Seq[K] {
	return func(yield func(K) bool) {
		var stack []int32
		for x := t.root; x != 0 || len(stack) > 0; {
			for ; x != 0; x = t.nodes[x].left {
				stack = append(stack, x)
			}
			x = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if !yield(t.nodes[x].key) {
				return
			}
			x = t.nodes[x].right
		}
	}
}

func (t *Tree[K]) alloc(key K) int32 {
	if i := t.free; i != 0 {
		t.free = t.nodes[i].left
		t.nodes[i] = node[K]{key: key}
		t.size++
		return i
	}
	if len(t.nodes) == 0 {
		t.nodes = append(t.nodes, node[K]{})
	}
	if len(t.nodes) > math.MaxInt32 {
		panic("splay: a tree holds at most 2^31-1 keys")
	}
	t.nodes = append(t.nodes, node[K]{key: key})
	t.size++
	return int32(len(t.nodes) - 1)
}
