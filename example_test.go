package splay_test

import (
	"fmt"

	"github.com/awskii/splay"
)

func Example() {
	var t splay.Tree
	t.Insert(10)
	t.Insert(20)
	t.Insert(30)

	fmt.Println(t.Search(20))
	fmt.Println(t.Search(25))

	fmt.Println(t.Remove(25), t.Remove(20), t.Len())
	// Output:
	// 20 true
	// 30 false
	// false true 2
}
