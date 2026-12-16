package main

import "fmt"

func main() {
	name := "Naruto"

	if name == "Naruto" {
		fmt.Println("Halo Naruto")
	} else if name == "Sasuke" {
		fmt.Println("Hello Sasuke")
	} else if name == "Kakashi" {
		fmt.Println("Hello Kakashi")
	} else {
		fmt.Println("Hai, Boleh kenalan?")
	}

	if length := len(name); length > 5 {
		fmt.Println("Nama terlalu panjang")
	} else {
		fmt.Println("Nama sudah benar")
	}
}