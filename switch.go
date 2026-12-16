package main

import "fmt"

func main() {
	name := "Naruto"

	switch name {
	case "Naruto":
		fmt.Println("Hello Naruto")
	default:
		fmt.Println("Hai, Boleh kenalan?")
	}

	switch length := len(name); length > 5 {
	case true:
		fmt.Println("Nama terlalu panjang")
	default:
		fmt.Println("Nama sudah benar")
	}

	length := len(name);
	switch {
	case length > 10:
		fmt.Println("Nama terlalu panjang")
	case length > 5:
		fmt.Println("Nama lumayan panjang")
	default: 
		fmt.Println("Panjang nama sudah oke")
	}
}