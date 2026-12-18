package helper

func SayHello(name string) string {
	return "Hello " + name
}

var Application string = "Golang"
var version string = "1.0.0"

// Tidak bisa di import ( Huruf kecil)
func sayGoodBye(name string) string {
	return "Goodbye " + name
}