// package splay_tree
package splay

import "math"

type Key int64

type Tree struct {
	nodes []node
	root  int32
	free  int32
	size  int
}

func NewTree(key Key) *Tree {
	t := &Tree{}
	t.Insert(key)
	return t
}

func (t *Tree) Len() int {
	return t.size
}

func (t *Tree) Insert(key Key) bool {
	if t.root == 0 {
		t.root = t.alloc(key)
		return true
	}
	t.splay(key)
	x := t.root
	rk := t.nodes[x].key
	if rk == key {
		return false
	}
	i := t.alloc(key)
	n := t.nodes
	if key < rk {
		n[i].left, n[i].right, n[x].left = n[x].left, x, 0
	} else {
		n[i].right, n[i].left, n[x].right = n[x].right, x, 0
	}
	t.root = i
	return true
}

func (t *Tree) Remove(key Key) bool {
	if t.root == 0 {
		return false
	}
	t.splay(key)
	n := t.nodes
	x := t.root
	if n[x].key != key {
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
	n[x] = node{left: t.free}
	t.free = x
	t.size--
	return true
}

func (t *Tree) Search(key Key) (Key, bool) {
	if t.root == 0 {
		return 0, false
	}
	t.splay(key)
	k := t.nodes[t.root].key
	return k, k == key
}

func (t *Tree) alloc(key Key) int32 {
	if i := t.free; i != 0 {
		t.free = t.nodes[i].left
		t.nodes[i] = node{key: key}
		t.size++
		return i
	}
	if len(t.nodes) == 0 {
		t.nodes = append(t.nodes, node{})
	}
	if len(t.nodes) > math.MaxInt32 {
		panic("splay: a tree holds at most 2^31-1 keys")
	}
	t.nodes = append(t.nodes, node{key: key})
	t.size++
	return int32(len(t.nodes) - 1)
}
