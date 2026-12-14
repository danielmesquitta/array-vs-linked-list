# Why an array beats a linked list

[![CI](https://github.com/danielmesquitta/array-vs-linked-list/actions/workflows/ci.yml/badge.svg)](https://github.com/danielmesquitta/array-vs-linked-list/actions/workflows/ci.yml)

## What this shows

A loop that adds up every value is O(n) for a slice and O(n) for a linked list. On real hardware the two are far apart: in these examples, the slice is about 400 times faster on 10 million values.

The reason is the CPU cache. A slice keeps its values side by side, so one trip to RAM brings 8 values, and the CPU loads the next ones before the loop asks. A linked list stores the address of the next node inside the current node. When the nodes are scattered in memory, almost every step waits for RAM.

The examples measure this, print the addresses, and show two cases where the gap is small.

## Requirements

- Go 1.24 or later. Tested with Go 1.24.0 and Go 1.27.5 on linux/amd64.
- About 1 GB of free memory. The largest examples build lists of 10 million nodes.
- `make` is optional.

## Run an example

```sh
git clone https://github.com/danielmesquitta/array-vs-linked-list.git
cd array-vs-linked-list
go run ./examples/01-scan
```

Output on an AMD Ryzen 9 7900X with Go 1.27.5:

```text
sum of 10000000 values: 49999995000000 (both layouts agree)
slice          0.21 ns per value
linked list   94.01 ns per value
the list is 452 times slower
```

Your numbers will differ. They depend on the CPU, the size of its caches and the speed of the RAM.

## The examples

| Example | Slide | What it shows |
| --- | --- | --- |
| [`scan`](scan/scan.go) | 01–02 | The `Node` type and the two loops, `SumSlice` and `SumList`. Both are O(n). |
| [`examples/01-scan`](examples/01-scan/main.go) | 03 | A slice against a linked list with scattered nodes, on 10 million values. |
| [`examples/02-addresses`](examples/02-addresses/main.go) | 04–06 | The distance in bytes from one value to the next, in each layout. |
| [`examples/03-nodes-in-order`](examples/03-nodes-in-order/main.go) | 07 | The same list with its nodes in order and with its nodes scattered. Only the addresses differ. |
| [`examples/04-sizes`](examples/04-sizes/main.go) | 08 | The gap at 1 thousand, 100 thousand and 10 million values. |

Each example checks its own result and exits with an error if the result is wrong. For example, `01-scan` fails if the two sums differ or if the list is not slower than the slice.

### Where the values are in memory

```sh
go run ./examples/02-addresses
```

```text
slice                  +8 +8 +8 +8 +8 +8 ...  (100.0% of steps stay within one cache line)
list, nodes in order   +16 +16 +16 +16 +16 +16 ...  (99.8% of steps stay within one cache line)
list, nodes scattered  +10444752 -7966256 +956224 -5473520 -1097344 +5166288 ...  (0.0% of steps stay within one cache line)

one value: 8 bytes, one node: 16 bytes, one cache line: 64 bytes
```

Each number is the distance in bytes to the next value. A slice always moves 8 bytes forward. A list that was built in one loop moves 16 bytes forward, because the Go allocator places the new nodes next to each other. The scattered list jumps millions of bytes in both directions.

### The pointer is not the cost

```sh
go run ./examples/03-nodes-in-order
```

```text
slice                    0.21 ns per value
list, nodes in order     0.75 ns per value
list, nodes scattered   92.18 ns per value
```

The two lists use the same node type and the same loop. The list with nodes in order is close to the slice, because its next node is almost always in a cache line that the CPU already loaded.

### Small data hides the gap

```sh
go run ./examples/04-sizes
```

```text
    values   slice (ns)   list (ns)   list / slice
      1000         0.24        0.74              3
    100000         0.19        6.68             36
  10000000         0.21       92.70            445
```

A list of 1 thousand nodes fits in the fastest CPU cache, so even random jumps are cheap. The gap opens when the data is larger than the cache.

### Benchmarks

The same measurements are also Go benchmarks:

```sh
go test -bench . ./scan
```

```text
cpu: AMD Ryzen 9 7900X 12-Core Processor
BenchmarkSumSlice/values=1000-24                 5458304             221.7 ns/op
BenchmarkSumSlice/values=100000-24                 60699             19784 ns/op
BenchmarkSumSlice/values=10000000-24                 529           2223222 ns/op
BenchmarkSumListInOrder/values=1000-24           1617922             740.5 ns/op
BenchmarkSumListInOrder/values=100000-24           16258             73771 ns/op
BenchmarkSumListInOrder/values=10000000-24           159           7513139 ns/op
BenchmarkSumListScattered/values=1000-24         1622424             741.7 ns/op
BenchmarkSumListScattered/values=100000-24          1714            671030 ns/op
BenchmarkSumListScattered/values=10000000-24           2         928981599 ns/op
```

Here the time is for one whole scan. Divide it by the number of values to get the time per value.

## How the scattered list is built

`NewScatteredList` allocates the nodes, shuffles them with a fixed seed, and then links them in the shuffled order. So the list order has no relation to the memory order. This is the worst case for a list. A real list is somewhere between "nodes in order" and "nodes scattered", and it moves toward scattered as the program inserts and removes nodes.

## Check everything

```sh
make check
```

This checks the format, runs `go vet`, runs the tests and runs every example. It takes about 30 seconds. Without `make`:

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test ./...
for example in examples/*/; do go run "./$example" || break; done
```

## Sources

- [The Go Programming Language Specification: Slice types](https://go.dev/ref/spec#Slice_types). A slice is "a descriptor for a contiguous segment of an underlying array".
- [Go runtime, `malloc.go`](https://go.dev/src/runtime/malloc.go). The allocator groups small objects by size class and places objects of one size in the same run of pages.
- [Package `container/list`](https://pkg.go.dev/container/list). The doubly linked list of the Go standard library.
- [Ulrich Drepper, "What every programmer should know about memory", part 2: CPU caches](https://lwn.net/Articles/252125/). Cache lines, and sequential against random walks of a linked list.
- [Ulrich Drepper, "What every programmer should know about memory", part 5: What programmers can do](https://lwn.net/Articles/255364/). How hardware prefetching starts, and its limits.

## License

[MIT](LICENSE)
