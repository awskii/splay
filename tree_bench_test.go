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
	t := treeOf(sequentialKeys())
	next := Key(benchSize)
	for k := next; k < next+benchBatch; k++ {
		t.Insert(k)
	}
	for k := next; k < next+benchBatch; k++ {
		t.Remove(k)
	}
	for i := 0; b.Loop(); i++ {
		if i > 0 && i%benchBatch == 0 {
			b.StopTimer()
			for k := next - benchBatch; k < next; k++ {
				t.Remove(k)
			}
			next -= benchBatch
			b.StartTimer()
		}
		t.Insert(next)
		next++
	}
}

func BenchmarkSearchIdle(b *testing.B) {
	t := treeOf(sequentialKeys())
	for i := 0; b.Loop(); i++ {
		t.Search(Key(i % benchSize))
	}
}

func BenchmarkInsertRandom(b *testing.B) {
	t := treeOf(randomKeys(1, benchSize))
	extra := randomKeys(2, benchBatch)
	for _, k := range extra {
		t.Insert(k)
	}
	for _, k := range extra {
		t.Remove(k)
	}
	for i := 0; b.Loop(); i++ {
		j := i % benchBatch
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
