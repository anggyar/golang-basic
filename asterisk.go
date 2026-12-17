package main

import "fmt"

type Address struct {
	City string;
	Province string;
	Country string;
}
func main() {
	address1 := Address{"Bandung", "Jawa Barat", "Indonesia"}
	address2 := &address1 // Pointer ke address1

	address2.City = "Jakarta"
	fmt.Println("Address1:", address1) //ikut berubah
	fmt.Println("Address2:", address2) 

	// address2 = &Address{"Konoha", "DKI Jakarta", "Indonesia"}
	// Asterisk akan merubah nilai dari address1 atau referensi memory yang ditunjuk oleh address2
	*address2 = Address{"Dumai", "Riau", "Indonesia"}
	fmt.Println(address1)
	fmt.Println(address2)
}