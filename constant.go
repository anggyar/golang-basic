package main

import "fmt"

func main() {
	const firstName string = "Naruto"
	const lastName = "Uzumaki"

	fmt.Println(firstName, lastName)

	//tidak bisa diubah
	// firstName = "Sasuke"

	const (
		companyName = "Konohagakure"
		country = "Japan"
	)

	fmt.Println(companyName, country)
}