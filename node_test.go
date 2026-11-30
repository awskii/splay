package splay

import (
	"testing"
)

func TestFind(t *testing.T) {
	t.Parallel()

	T := NewTree(1)
	for i := 2; i <= 20; i++ {
		T.Insert(Key(i))
	}

	res := T.root.find(20)
	if res == nil {
		t.Fatalf("Result can be nil only if node is nil, got node %v", res)
	} else if res.key != 20 {
		t.Fatalf("Expected node with key %d but got %d", 20, res.key)
	}

	res = T.root.find(10)
	if res == nil {
		t.Fatalf("Result can be nil only if node is nil, got node %v", res)
	} else if res.key != 10 {
		t.Fatalf("Expected node with key %d but got %d", 10, res.key)
	}
}
