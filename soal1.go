package main

import "fmt"

func rataRata(nilai [5]float64) float64 {
	var total float64

	for i := 0; i < 5; i++ {
		total += nilai[i]
	}
	return total / 5
}

func jumlahRemedial(nilai [5]float64) int {
	jumlah := 0

	for i := 0; i < 5; i++ {
		if nilai[i] < 65 {
			jumlah++
		}
	}

	return jumlah
}

func main() {
	var nilai = [5]float64{70, 55, 80, 60, 92}
	fmt.Println("Rata-rata nilai kelas:", rataRata(nilai))

	fmt.Println("Jumlah mahasiswa remedial:", jumlahRemedial(nilai))

	fmt.Println("Daftar mahasiswa yang remedial:")

	for i := 0; i < 5; i++ {
		if nilai[i] < 65 {
			fmt.Printf("Mahasiswa nomor %d dengan nilai %.0f\n", i+1, nilai[i])
		}
	}
}
