# splay

[![Go Reference](https://pkg.go.dev/badge/github.com/awskii/splay.svg)](https://pkg.go.dev/github.com/awskii/splay)
[![Go](https://github.com/awskii/splay/actions/workflows/go.yml/badge.svg)](https://github.com/awskii/splay/actions/workflows/go.yml)

A non-recursive splay tree in Go. Every access splays the touched node to the root, so recently used keys stay cheap to reach.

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
found := n.Key() == 25 // false: Search returns the nearest node it splayed

t.Remove(25) // nil: the key is not in the tree, nothing is removed
t.Remove(20) // the removed node
```

`Key` is `int64`. `Search` returns the last node on the search path, which is the key itself when it is present. Compare `Key()` to tell a hit from a miss. `Split` and `Merge` are exported for range operations.

## Tests

```
$ go test -race -cover
ok  	github.com/awskii/splay	coverage: 100.0% of statements
```

## Benchmarks

Apple M5 Max, Go 1.26.8, `-benchtime 500ms`, median of 8 runs. Each benchmark uses its own tree of up to 2^20 keys.

| Benchmark | time/op | B/op | allocs/op |
|---|---|---|---|
| InsertIdle (sequential keys) | 20.8 ns | 32 | 1 |
| SearchIdle (sequential keys) | 20.3 ns | 0 | 0 |
| InsertRandom | 460.0 ns | 32 | 1 |
| SearchRandom | 424.8 ns | 0 | 0 |

## Licence

[MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE), at your option.
