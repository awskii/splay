package splay

type Node struct {
	left  *Node
	right *Node
	key   Key
}

func newNode(l, r *Node, key Key) *Node {
	return &Node{left: l, right: r, key: key}
}

func (n *Node) Key() Key {
	return n.key
}

func (n *Node) find(key Key) *Node {
	if n == nil {
		return nil
	}
	var header Node
	l, r, t := &header, &header, n
	for {
		if key < t.key {
			if t.left == nil {
				break
			}
			if key < t.left.key {
				y := t.left
				t.left, y.right = y.right, t
				t = y
				if t.left == nil {
					break
				}
			}
			r.left, r, t = t, t, t.left
		} else if key > t.key {
			if t.right == nil {
				break
			}
			if key > t.right.key {
				y := t.right
				t.right, y.left = y.left, t
				t = y
				if t.right == nil {
					break
				}
			}
			l.right, l, t = t, t, t.right
		} else {
			break
		}
	}
	l.right, r.left = t.left, t.right
	t.left, t.right = header.right, header.left
	return t
}
