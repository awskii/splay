// package splay_tree
package splay

type Key int64

type Tree struct {
	root *Node
}

func NewTree(key Key) *Tree {
	return NewTreeFromNode(newNode(nil, nil, key))
}

func NewTreeFromNode(root *Node) *Tree {
	return &Tree{root: root}
}

func (t *Tree) Insert(key Key) *Node {
	r := t.root.find(key)
	if r != nil && r.key == key {
		t.root = r
		return r
	}
	n := &Node{key: key}
	if r != nil {
		if r.key < key {
			n.left, n.right, r.right = r, r.right, nil
		} else {
			n.right, n.left, r.left = r, r.left, nil
		}
	}
	t.root = n
	return n
}

func (t *Tree) Remove(key Key) *Node {
	t.root = t.Search(key)
	if t.root == nil || t.root.key != key {
		return nil
	}
	el := t.root
	t.root = Merge(t.root.left, t.root.right)
	return el
}

func (t *Tree) Split(key Key) (*Node, *Node) {
	if t.root == nil {
		return nil, nil
	}

	var (
		L, R *Node
		root = t.root.find(key)
	)
	t.root = nil

	if root.key == key {
		return root.left, root.right
	}

	if root.key < key {
		R, root.right = root.right, nil
		return root, R
	} else {
		L, root.left = root.left, nil
		return L, root
	}
}

func (t *Tree) Search(key Key) *Node {
	t.root = t.root.find(key)
	return t.root
}

// All keys of L(eft) tree should be lesser than R(ight) keys
func Merge(L, R *Node) *Node {
	if L == nil {
		return R
	}
	if R == nil {
		return L
	}

	R = R.find(L.key)
	R.left = L
	return R
}
