package scan

import (
	"fmt"
	"testing"
)

func TestSumsAgree(t *testing.T) {
	for _, n := range []int{0, 1, 2, 1_000, 100_000} {
		want := Total(n)
		if got := SumSlice(NewSlice(n)); got != want {
			t.Errorf("SumSlice with %d values = %d, want %d", n, got, want)
		}
		if got := SumList(NewList(n)); got != want {
			t.Errorf("SumList with %d nodes in order = %d, want %d", n, got, want)
		}
		if got := SumList(NewScatteredList(n)); got != want {
			t.Errorf("SumList with %d scattered nodes = %d, want %d", n, got, want)
		}
	}
}

func TestListLength(t *testing.T) {
	const n = 1_000
	for name, head := range map[string]*Node{
		"in order":  NewList(n),
		"scattered": NewScatteredList(n),
	} {
		count := 0
		for node := head; node != nil; node = node.Next {
			if node.Value != int64(count) {
				t.Fatalf("%s: node %d has value %d", name, count, node.Value)
			}
			count++
		}
		if count != n {
			t.Errorf("%s: list has %d nodes, want %d", name, count, n)
		}
	}
}

func TestPerValueRejectsWrongSum(t *testing.T) {
	if _, err := PerValue(10, func() int64 { return -1 }); err == nil {
		t.Error("PerValue accepted a wrong sum")
	}
}

// Run the benchmarks with: go test -bench . ./scan
//
// The reported time is for one whole scan. Divide it by the number of values
// to compare sizes.
var sizes = []int{1_000, 100_000, 10_000_000}

func BenchmarkSumSlice(b *testing.B) {
	for _, n := range sizes {
		xs := NewSlice(n)
		b.Run(fmt.Sprintf("values=%d", n), func(b *testing.B) {
			for b.Loop() {
				SumSlice(xs)
			}
		})
	}
}

func BenchmarkSumListInOrder(b *testing.B) {
	for _, n := range sizes {
		head := NewList(n)
		b.Run(fmt.Sprintf("values=%d", n), func(b *testing.B) {
			for b.Loop() {
				SumList(head)
			}
		})
	}
}

func BenchmarkSumListScattered(b *testing.B) {
	for _, n := range sizes {
		head := NewScatteredList(n)
		b.Run(fmt.Sprintf("values=%d", n), func(b *testing.B) {
			for b.Loop() {
				SumList(head)
			}
		})
	}
}
