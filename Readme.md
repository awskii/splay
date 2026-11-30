# splay

[![Go Reference](https://pkg.go.dev/badge/github.com/awskii/splay.svg)](https://pkg.go.dev/github.com/awskii/splay)
[![Go](https://github.com/awskii/splay/actions/workflows/go.yml/badge.svg)](https://github.com/awskii/splay/actions/workflows/go.yml)

A non-recursive, top-down splay tree of `int64` keys in Go. Every access splays the touched node to the root, so recently used keys stay cheap to reach. Nodes live in one slice with `int32` links: 16 bytes each, with no pointers for the GC to scan. Removed nodes are reused, and the slice never shrinks. A tree holds at most 2^31-1 keys.

## Install

```
go get github.com/awskii/splay
```

## Usage

```go
var t splay.Tree
t.Insert(10)
t.Insert(20) // true: the key was added
t.Insert(20) // false: the key is already there

k, ok := t.Search(25) // 20, false: the last key on the search path

t.Remove(25) // false: nothing removed
t.Remove(20) // true
t.Len()      // 1
```

The zero `Tree` is empty and ready to use. `Search` returns the key of the last node on the search path and whether it is the key asked for; on an empty tree it returns `0, false`.

## Tests

```
$ go test -race -cover
ok  	github.com/awskii/splay	coverage: 100.0% of statements
```

## Benchmarks

Apple M5 Max, Go 1.26.8, `-benchtime 500ms`, median of 8 runs. Each benchmark runs on its own tree of 2^20 keys. The insert benchmarks add batches of 2^16 keys and remove each batch, untimed, before the next. An insert allocates only when the slice grows.

| Benchmark | time/op | B/op | allocs/op |
|---|---|---|---|
| InsertIdle (sequential keys) | 4.5 ns | 0 | 0 |
| SearchIdle (sequential keys) | 10.0 ns | 0 | 0 |
| InsertRandom | 229.5 ns | 0 | 0 |
| SearchRandom | 207.4 ns | 0 | 0 |

## Licence

[MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE), at your option.
