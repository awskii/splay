# splay

[![Go Reference](https://pkg.go.dev/badge/github.com/awskii/splay.svg)](https://pkg.go.dev/github.com/awskii/splay)
[![Go](https://github.com/awskii/splay/actions/workflows/go.yml/badge.svg)](https://github.com/awskii/splay/actions/workflows/go.yml)

A non-recursive, top-down splay tree in Go. Every access splays the touched node to the root, so recently used keys stay cheap to reach.

## Install

```
go get github.com/awskii/splay
```

## Usage

```go
t := splay.NewTree(10)
t.Insert(20)
t.Insert(30)

n := t.Search(25)
found := n != nil && n.Key() == 25 // false: n is the last node on the search path

t.Remove(25) // nil: the key is not in the tree, nothing is removed
t.Remove(20) // the removed node
```

`Key` is `int64`. `Search` returns the last node on the search path, which is the key itself when it is present, and nil on an empty tree. Compare `Key()` to tell a hit from a miss.

`Split(key)` takes the tree apart: it returns the subtrees below and above `key`, drops the node that holds `key`, and leaves the tree empty. `Merge(L, R)` joins two subtrees when every key in `L` is below every key in `R`; wrap the result with `NewTreeFromNode`.

## Tests

```
$ go test -race -cover
ok  	github.com/awskii/splay	coverage: 100.0% of statements
```

## Benchmarks

Apple M5 Max, Go 1.26.8, `-benchtime 500ms`, median of 8 runs. Each benchmark runs on its own tree of 2^20 keys. The insert benchmarks add batches of 2^16 keys and remove each batch, untimed, before the next. Inserting a new key allocates one 24-byte node; inserting a key that is already present returns its node and allocates nothing.

| Benchmark | time/op | B/op | allocs/op |
|---|---|---|---|
| InsertIdle (sequential keys) | 18.1 ns | 32 | 1 |
| SearchIdle (sequential keys) | 21.0 ns | 0 | 0 |
| InsertRandom | 422.2 ns | 32 | 1 |
| SearchRandom | 405.5 ns | 0 | 0 |

## Licence

[MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE), at your option.
