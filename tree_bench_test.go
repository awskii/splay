package splay

import (
	"math/rand"
	"testing"
)

const (
	benchSize  = 1 << 20
	benchBatch = 1 << 16
)

func randomKeys(seed int64, n int) []Key {
	r := rand.New(rand.NewSource(seed))
	keys := make([]Key, n)
	for i := range keys {
		keys[i] = Key(r.Int63())
	}
	return keys
}

func sequentialKeys(from Key, n int) []Key {
	keys := make([]Key, n)
	for i := range keys {
		keys[i] = from + Key(i)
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

func benchInsert(b *testing.B, keys, extra []Key) {
	t := treeOf(keys)
	for _, k := range extra {
		t.Insert(k)
	}
	for _, k := range extra {
		t.Remove(k)
	}
	for i := 0; b.Loop(); i++ {
		j := i % len(extra)
		if i > 0 && j == 0 {
			b.StopTimer()
			for _, k := range extra {
				t.Remove(k)
			}
			b.StartTimer()
		}
		t.Insert(extra[j])
	}
}

func BenchmarkInsertIdle(b *testing.B) {
	benchInsert(b, sequentialKeys(0, benchSize), sequentialKeys(benchSize, benchBatch))
}

func BenchmarkSearchIdle(b *testing.B) {
	t := treeOf(sequentialKeys(0, benchSize))
	for i := 0; b.Loop(); i++ {
		t.Search(Key(i % benchSize))
	}
}

func BenchmarkInsertRandom(b *testing.B) {
	benchInsert(b, randomKeys(1, benchSize), randomKeys(2, benchBatch))
}

func BenchmarkSearchRandom(b *testing.B) {
	keys := randomKeys(1, benchSize)
	t := treeOf(keys)
	for i := 0; b.Loop(); i++ {
		k := keys[i%benchSize]
		if e := t.Search(k); e.key != k {
			b.Fatalf("Wrong element got: %d want: %d", e.key, k)
		}
	}
}
