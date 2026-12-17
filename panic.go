package main

import "fmt"

func endApp () {
	fmt.Println("End app")
	messageError := recover()
	fmt.Println(messageError)
}

func runApp(error bool) {
	defer endApp()
	if error {
		panic("Ups Error")
	}
}

func main() {
	runApp(true)
	fmt.Println("Program terus berlanjut walau terjadi panic")
}