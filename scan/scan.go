// Package scan adds up the same numbers stored in a slice and in a linked list.
//
// Both loops read every value once, so both are O(n). They differ only in where
// the values are in memory.
package scan

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"time"
)

// Node is one element of a singly linked list.
type Node struct {
	Value int64
	Next  *Node
}

// SumSlice adds up the values of a slice.
func SumSlice(xs []int64) int64 {
	var sum int64
	for _, x := range xs {
		sum += x
	}
	return sum
}

// SumList adds up the values of a linked list.
func SumList(head *Node) int64 {
	var sum int64
	for n := head; n != nil; n = n.Next {
		sum += n.Value
	}
	return sum
}

// Total is the sum of 0, 1, ..., n-1. Every layout below holds these values.
func Total(n int) int64 {
	return int64(n) * int64(n-1) / 2
}

// NewSlice returns the values 0, 1, ..., n-1 in one block of memory.
func NewSlice(n int) []int64 {
	xs := make([]int64, n)
	for i := range xs {
		xs[i] = int64(i)
	}
	return xs
}

// NewList returns a list with the values 0, 1, ..., n-1.
//
// It allocates the nodes one after the other, so the allocator places most of
// them next to each other, in list order.
func NewList(n int) *Node {
	return link(allocate(n))
}

// NewScatteredList returns a list with the values 0, 1, ..., n-1 whose nodes
// are in a random order in memory.
//
// This is the state of a list in a program that inserts and removes nodes for
// a long time: the next node can be anywhere on the heap.
func NewScatteredList(n int) *Node {
	nodes := allocate(n)
	// A fixed seed gives the same order on every run.
	random := rand.New(rand.NewPCG(1, 2))
	random.Shuffle(len(nodes), func(i, j int) {
		nodes[i], nodes[j] = nodes[j], nodes[i]
	})
	return link(nodes)
}

// allocate creates n nodes, each with its own allocation, as a real list does.
func allocate(n int) []*Node {
	nodes := make([]*Node, n)
	for i := range nodes {
		nodes[i] = &Node{}
	}
	return nodes
}

// link joins the nodes in the given order and numbers them from 0.
func link(nodes []*Node) *Node {
	if len(nodes) == 0 {
		return nil
	}
	for i, node := range nodes {
		node.Value = int64(i)
		if i+1 < len(nodes) {
			node.Next = nodes[i+1]
		}
	}
	return nodes[0]
}

// PerValue measures sum and returns the time it needs for one value, in
// nanoseconds. sum must add up the values 0, 1, ..., n-1.
//
// One scan of a small n is too short to measure, so each run repeats the scan
// until it has read about 10 million values. The result is the best of five
// runs, because other work on the machine can only make a run slower.
func PerValue(n int, sum func() int64) (float64, error) {
	repeats := max(1, 10_000_000/n)
	// Finish any garbage collection now, so it does not run during the scan.
	runtime.GC()

	var best time.Duration
	for run := range 5 {
		start := time.Now()
		for range repeats {
			if got := sum(); got != Total(n) {
				return 0, fmt.Errorf("sum is %d, want %d", got, Total(n))
			}
		}
		if elapsed := time.Since(start); run == 0 || elapsed < best {
			best = elapsed
		}
	}
	return float64(best.Nanoseconds()) / float64(repeats*n), nil
}
