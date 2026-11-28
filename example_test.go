package splay_test

import (
	"fmt"

	"github.com/awskii/splay"
)

func Example() {
	t := splay.NewTree(10)
	t.Insert(20)
	t.Insert(30)

	fmt.Println(t.Search(20).Key())
	fmt.Println(t.Search(25).Key() == 25)

	fmt.Println(t.Remove(25) == nil)
	fmt.Println(t.Remove(20).Key())
	fmt.Println(t.Search(20).Key())
	// Output:
	// 20
	// false
	// true
	// 20
	// 10
}
