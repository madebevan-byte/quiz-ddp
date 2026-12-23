
package main

import "fmt"

func totalToko(penjualan [3][3]int, toko int) int {
	total := 0

	for i := 0; i < 3; i++ {
		total += penjualan[toko][i]
	}

	return total
}
