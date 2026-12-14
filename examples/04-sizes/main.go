// Scan a slice and a scattered list at three sizes.
//
// A small list fits in the CPU cache, so even random jumps are cheap. The gap
// opens when the data is larger than the cache.
package main

import (
	"fmt"
	"log"

	"github.com/danielmesquitta/array-vs-linked-list/scan"
)

func main() {
	fmt.Println("    values   slice (ns)   list (ns)   list / slice")

	var ratios []float64
	for _, n := range []int{1_000, 100_000, 10_000_000} {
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

		fmt.Printf("%10d   %10.2f   %9.2f   %12.0f\n", n, slice, list, list/slice)
		ratios = append(ratios, list/slice)
	}

	if first, last := ratios[0], ratios[len(ratios)-1]; last <= first {
		log.Fatal("expected the gap to grow when the data no longer fits in the cache")
	}
}
