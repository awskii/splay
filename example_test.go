package splay_test

import (
	"fmt"
	"slices"

	"github.com/awskii/splay"
)

func Example() {
	var t splay.Tree[int]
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

func ExampleTree_All() {
	t := splay.NewTree("pear")
	t.Insert("apple")
	t.Insert("fig")

	fmt.Println(slices.Collect(t.All()))
	fmt.Println(t.Min())
	fmt.Println(t.Max())
	// Output:
	// [apple fig pear]
	// apple true
	// pear true
}
