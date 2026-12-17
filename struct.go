package main

import "fmt"

type Customer struct {
	Name string;
	Address string;
	Age int;
}

func (customer Customer) sayHello(name string) {
	fmt.Println("Hello", name, ", my name is", customer.Name)
}
func main() {
	var naruto Customer
	naruto.Name = "Naruto Uzumaki"
	naruto.Address = "Konoha"
	naruto.Age = 17

	fmt.Println(naruto)
	fmt.Println(naruto.Name)
	fmt.Println(naruto.Address)
	fmt.Println(naruto.Age)

	sasuke := Customer{
		Name: "Sasuke Uchiha",
		Address: "Konoha",
		Age: 17,
	}
	fmt.Println(sasuke)

	kakashi := Customer{
		"Kakashi Hatake",
		"Konoha",
		27,
	}
	fmt.Println(kakashi)

	kakashi.sayHello("Gaara")
	sasuke.sayHello("Sai")
	naruto.sayHello("Hinata")
}