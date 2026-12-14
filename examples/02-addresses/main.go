// Print where each layout keeps its values in memory.
//
// For each layout, the program prints the distance in bytes from one value to
// the next. A slice always moves 8 bytes forward. A scattered list jumps to an
// address that the CPU cannot predict.
package main

import (
	"fmt"
	"log"
	"unsafe"

	"github.com/danielmesquitta/array-vs-linked-list/scan"
)

const (
	n     = 1_000_000
	shown = 6
	// A cache line is 64 bytes on most CPUs. The CPU loads memory one line at a time.
	cacheLine = 64
)

func main() {
	xs := scan.NewSlice(n)
	sliceAt := make([]uintptr, n)
	for i := range xs {
		sliceAt[i] = uintptr(unsafe.Pointer(&xs[i]))
	}

	sliceNear := report("slice", sliceAt)
	inOrderNear := report("list, nodes in order", addresses(scan.NewList(n)))
	scatteredNear := report("list, nodes scattered", addresses(scan.NewScatteredList(n)))

	fmt.Printf("\none value: %d bytes, one node: %d bytes, one cache line: %d bytes\n",
		unsafe.Sizeof(xs[0]), unsafe.Sizeof(scan.Node{}), cacheLine)

	if sliceNear != 1 {
		log.Fatal("expected every slice value to be 8 bytes after the one before it")
	}
	if inOrderNear < 0.9 {
		log.Fatal("expected most nodes of a new list to be next to each other")
	}
	if scatteredNear > 0.1 {
		log.Fatal("expected most nodes of the scattered list to be far apart")
	}
}

// addresses returns the address of each node, in list order.
func addresses(head *scan.Node) []uintptr {
	var at []uintptr
	for node := head; node != nil; node = node.Next {
		at = append(at, uintptr(unsafe.Pointer(node)))
	}
	return at
}

// report prints the first steps of a layout. It returns the share of steps
// that stay close: less than one cache line away from the value before.
func report(name string, at []uintptr) float64 {
	fmt.Printf("%-22s", name)
	near := 0
	for i := 1; i < len(at); i++ {
		step := int(at[i]) - int(at[i-1])
		if i <= shown {
			fmt.Printf(" %+d", step)
		}
		if -cacheLine < step && step < cacheLine {
			near++
		}
	}
	share := float64(near) / float64(len(at)-1)
	fmt.Printf(" ...  (%.1f%% of steps stay within one cache line)\n", 100*share)
	return share
}
