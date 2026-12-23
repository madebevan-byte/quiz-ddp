package main

import "fmt"

func tabungan(n int) int {
	if n == 0 {
		return 0
	}

	if n%2 != 0 {
		return n + tabungan(n-1)
	}

	return (2 * n) + tabungan(n-1)
}

func main() {
	n := 7

	fmt.Println("Program menghitung tabungan")
	fmt.Printf("Jumlah hari: %d\n", n)
	fmt.Printf("Total tabungan: %d koin\n", tabungan(n))
}
