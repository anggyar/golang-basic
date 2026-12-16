package main

import "fmt"

func main() {
	names := [...]string {
		"Anggyar",
		"Muhamad",
		"Yahya",
		"Eren",
		"Jeager",
		"Naruto",
		"Kakashi",
		"Sasuke",
		"Neji",
		"Sakura",
	}

	slice1 := names[3:5]
	fmt.Println(slice1)

	slice2 := names[:3]
	fmt.Println(slice2)

	slice3 := names[5:]
	fmt.Println(slice3)

	slice4 := names[:]
	fmt.Println(slice4)

	days := [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	fmt.Println("Data Days Lama: ", days)

	daySlice1 := days[5:] //[Sabtu Minggu]
	fmt.Println("Data Day Slice 1: ", daySlice1)

	daySlice1[0] = "Sabtu Baru"
	daySlice1[1] = "Minggu Baru"
	fmt.Println("Data Day Slice 1 Baru: ", daySlice1)
	fmt.Println("Data Day Baru: ", days)

	// Mencoba menambahkan data slice, namun ukuran array tidak cukup. Sehingga daySlice2 menjadi array baru
	daySlice2 := append(daySlice1, "Libur Baru")
	daySlice2[0] = "Bukan Libur"
	fmt.Println(daySlice1)
	fmt.Println(daySlice2)
	fmt.Println(days)

	var makeNewSlice []string = make([]string, 2, 5)
	makeNewSlice[0] = "Ichimaru"
	makeNewSlice[1] = "Gin"
	//makeNewSlice[2] = "nama" -> Error, karena length = 2 (index 0 dan 1). Namun kita bisa menggunakan append

	fmt.Println("Data Make New Slice: ", makeNewSlice)
	fmt.Println("Panjang Make New Slice: ",len(makeNewSlice))
	fmt.Println("Kapasitas Make New Slice: ",cap(makeNewSlice))

	makeNewSlice2 := append(makeNewSlice, "Tousen")
	fmt.Println("Data Make New Slice 2: ", makeNewSlice2)
	fmt.Println("Panjang Make New Slice 2: ",len(makeNewSlice2))
	fmt.Println("Kapasitas Make New Slice 2: ",cap(makeNewSlice2))

	makeNewSlice2[0] = "Kagura"
	fmt.Println(makeNewSlice2)
	fmt.Println(makeNewSlice)

	fromSlice := days[:] //membuat slice dari days
	toSlice := make([]string, len(fromSlice), cap(fromSlice))

	copy(toSlice, fromSlice)
	fmt.Println("Data fromSlice: ", fromSlice)
	fmt.Println("Data toSlice: ", toSlice)

	iniArray := [...]int{1, 2, 3, 4, 5}
	iniSlice := []int{1, 2, 3, 4, 5}

	fmt.Println(iniArray)
	fmt.Println(iniSlice)
}