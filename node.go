package splay

type node struct {
	key         Key
	left, right int32
}

func (t *Tree) splay(key Key) {
	n := t.nodes
	n[0].left, n[0].right = 0, 0
	var l, r int32
	x := t.root
	for {
		if key < n[x].key {
			y := n[x].left
			if y == 0 {
				break
			}
			if key < n[y].key {
				n[x].left, n[y].right = n[y].right, x
				x = y
				if n[x].left == 0 {
					break
				}
			}
			n[r].left, r, x = x, x, n[x].left
		} else if key > n[x].key {
			y := n[x].right
			if y == 0 {
				break
			}
			if key > n[y].key {
				n[x].right, n[y].left = n[y].left, x
				x = y
				if n[x].right == 0 {
					break
				}
			}
			n[l].right, l, x = x, x, n[x].right
		} else {
			break
		}
	}
	n[l].right, n[r].left = n[x].left, n[x].right
	n[x].left, n[x].right = n[0].right, n[0].left
	t.root = x
}
