package main

import "fmt"

func main() {
	type NoKTP string;

	var ktpAnggy NoKTP = "112233441234"

	var contoh string = "22222222222"

	var contohKTP NoKTP = NoKTP(contoh);

	fmt.Println(ktpAnggy)
	fmt.Println(contohKTP)
}