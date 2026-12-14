// Scan the same linked list twice: once with its nodes in order in memory,
// once with its nodes scattered.
//
// The loop and the node type are the same. Only the addresses differ. This
// shows that the pointer is not the cost. The cost is where the pointer leads.
package main

import (
	"fmt"
	"log"

	"github.com/danielmesquitta/array-vs-linked-list/scan"
)

const n = 10_000_000

func main() {
	xs := scan.NewSlice(n)
	inOrderHead := scan.NewList(n)
	scatteredHead := scan.NewScatteredList(n)

	slice, err := scan.PerValue(n, func() int64 { return scan.SumSlice(xs) })
	if err != nil {
		log.Fatal(err)
	}
	inOrder, err := scan.PerValue(n, func() int64 { return scan.SumList(inOrderHead) })
	if err != nil {
		log.Fatal(err)
	}
	scattered, err := scan.PerValue(n, func() int64 { return scan.SumList(scatteredHead) })
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("slice                  %6.2f ns per value\n", slice)
	fmt.Printf("list, nodes in order   %6.2f ns per value\n", inOrder)
	fmt.Printf("list, nodes scattered  %6.2f ns per value\n", scattered)

	if scattered <= inOrder {
		log.Fatal("expected the scattered list to be slower than the list in order")
	}
}
