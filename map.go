package main

import "fmt"

func main() {
	// var person map[string]string = map[string]string {}
	// person["name"] = "Naruto"
	// person["address"] = "Konohagakure"

	person := map[string]string {
		"name": "Naruto",
		"address": "Konohagakure",
	}

	fmt.Println(person["name"])
	fmt.Println(person["address"])
	fmt.Println(person)

	// fmt.Println(person["no_key"]) //will return empty string, since person is map string to string

	book := make(map[string]string)
	book["title"] = "Naruto Shippuden Vol. 1"
	book["author"] = "Masashi Kishimoto"
	book["ups"] = "This is wrong"

	fmt.Println(book)

	delete(book, "ups")

	fmt.Println(book)


}