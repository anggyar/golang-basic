package main

import "fmt"

func main() {
	// counter:= 1;

	// for counter <= 10 {
	// 	fmt.Println("Perulangan Ke: ", counter)
	// 	counter++
	// }

	for counter:= 1; counter <= 10; counter++ {
		fmt.Println("Perulangan ke: ", counter)
	}

	fmt.Println("Selesai..")

	fmt.Println("================================")
	fmt.Println("Traditional for")
	fmt.Println("================================")
	// RANGEEEEE
	names := []string{"Anggyar", "Naruto", "Sasuke", "Kakashi"}
	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}

	fmt.Println("================================")
	fmt.Println("Range for")
	fmt.Println("================================")

	for index, name := range names {
		fmt.Println("Index: ", index, "Name: ", name)
	}

	for _, name := range names {
		fmt.Println("Name: ", name)
	}
}