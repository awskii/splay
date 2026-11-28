package splay

import (
	"math/rand"
	"testing"
)

const benchSize = 1 << 20

func randomKeys() []Key {
	r := rand.New(rand.NewSource(1))
	keys := make([]Key, benchSize)
	for i := range keys {
		keys[i] = Key(r.Int63())
	}
	return keys
}

func sequentialKeys() []Key {
	keys := make([]Key, benchSize)
	for i := range keys {
		keys[i] = Key(i)
	}
	return keys
}

func treeOf(keys []Key) *Tree {
	t := NewTree(keys[0])
	for _, k := range keys[1:] {
		t.Insert(k)
	}
	return t
}

func BenchmarkInsertIdle(b *testing.B) {
	t := NewTree(0)
	for i := 0; b.Loop(); i++ {
		if i%benchSize == 0 {
			b.StopTimer()
			t = NewTree(0)
			b.StartTimer()
		}
		t.Insert(Key(i % benchSize))
	}
}

func BenchmarkSearchIdle(b *testing.B) {
	t := treeOf(sequentialKeys())
	for i := 0; b.Loop(); i++ {
		t.Search(Key(i % benchSize))
	}
}

func BenchmarkInsertRandom(b *testing.B) {
	keys := randomKeys()
	t := NewTree(keys[0])
	for i := 0; b.Loop(); i++ {
		if i%benchSize == 0 {
			b.StopTimer()
			t = NewTree(keys[0])
			b.StartTimer()
		}
		t.Insert(keys[i%benchSize])
	}
}

func BenchmarkSearchRandom(b *testing.B) {
	keys := randomKeys()
	t := treeOf(keys)
	for i := 0; b.Loop(); i++ {
		k := keys[i%benchSize]
		if e := t.Search(k); e.key != k {
			b.Fatalf("Wrong element got: %d want: %d", e.key, k)
		}
	}
}
