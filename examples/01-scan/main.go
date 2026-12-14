// Add up 10 million numbers, first in a slice, then in a linked list.
//
// Both loops are O(n). The list is much slower, because its nodes are
// scattered in memory and each step waits for RAM.
package main

import (
	"fmt"
	"log"

	"github.com/danielmesquitta/array-vs-linked-list/scan"
)

const n = 10_000_000

func main() {
	xs := scan.NewSlice(n)
	head := scan.NewScatteredList(n)

	slice, err := scan.PerValue(n, func() int64 { return scan.SumSlice(xs) })
	if err != nil {
		log.Fatal(err)
	}
	list, err := scan.PerValue(n, func() int64 { return scan.SumList(head) })
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("sum of %d values: %d (both layouts agree)\n", n, scan.Total(n))
	fmt.Printf("slice        %6.2f ns per value\n", slice)
	fmt.Printf("linked list  %6.2f ns per value\n", list)
	fmt.Printf("the list is %.0f times slower\n", list/slice)

	if list <= slice {
		log.Fatal("expected the scattered list to be slower than the slice")
	}
}
