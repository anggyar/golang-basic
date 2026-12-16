package main

import "fmt"

func main() {
	var names [3]string

	names[0] = "Naruto"
	names[1] = "Eren"
	names[2] = "Itachi"

	fmt.Println(names)
	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])

	// Will throws error because array has fixed size, size is 3 so max index is 2
	// names[3] = "Budi"

	var nilaiUjian = [3]int {
		90,
		85,
		93,
	}

	var jumlahPesertaUjian = len(nilaiUjian);
	fmt.Println("Total peserta ujian: ", jumlahPesertaUjian)
	fmt.Println("Nilai Akhir:", nilaiUjian)

	var values = [...]int {
		100,
		80,
		90,
		85,
	}

	fmt.Println(values)
	fmt.Println(len(values))

}