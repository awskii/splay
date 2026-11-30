package splay

import "cmp"

type node[K cmp.Ordered] struct {
	key         K
	left, right int32
}

func (*Tree[K]) less(a, b K) bool {
	return a < b || a != a && b == b
}

func (*Tree[K]) equal(a, b K) bool {
	return a == b || a != a && b != b
}

func (t *Tree[K]) splay(key K) {
	n := t.nodes
	h := &n[0]
	h.left, h.right = 0, 0
	l, r := h, h
	x := t.root
	nx := &n[x]
	for {
		if t.less(key, nx.key) {
			y := nx.left
			if y == 0 {
				break
			}
			ny := &n[y]
			if t.less(key, ny.key) {
				nx.left, ny.right = ny.right, x
				x, nx = y, ny
				if nx.left == 0 {
					break
				}
			}
			r.left, r = x, nx
			x = nx.left
			nx = &n[x]
		} else if t.less(nx.key, key) {
			y := nx.right
			if y == 0 {
				break
			}
			ny := &n[y]
			if t.less(ny.key, key) {
				nx.right, ny.left = ny.left, x
				x, nx = y, ny
				if nx.right == 0 {
					break
				}
			}
			l.right, l = x, nx
			x = nx.right
			nx = &n[x]
		} else {
			break
		}
	}
	l.right, r.left = nx.left, nx.right
	nx.left, nx.right = h.right, h.left
	t.root = x
}
