package main

import (
	"belajar-golang-dasar/helper"
	"fmt"
)



func main() {
	fmt.Println(helper.SayHello("Anggyar"))
	fmt.Println(helper.Application)
	// fmt.Println(helper.version) // Error tidak bisa diakses karena Huruf kecil
}