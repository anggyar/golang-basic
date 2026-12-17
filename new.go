package main

import "fmt"

type Address struct {
	City string
	Province string
	Country string
}


func main() {
	var alamat1 *Address = new(Address)
	var alamat2 *Address = alamat1

	alamat2.City = "Dumai"

	fmt.Println(alamat1)
	fmt.Println(alamat2)
}