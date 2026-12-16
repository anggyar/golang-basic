package main

import "fmt"

func getHello(name string) string  {
	hello := "Hello " + name;
	return hello
}

func main() {
	result := getHello("Naruto Uzumaki");
	fmt.Println(result)

	fmt.Println(getHello("Sasuke Uchiha"))
	fmt.Println(getHello("Kakashi Hatake"))
}