package main

import "fmt"

func main() {
	type NoKTP string

	var ktpKu NoKTP = "11111111111"

	fmt.Println(ktpKu)

	// jika sudah mempunyai variable, tapi ingin diganti menjadi alias/type decalration
	var contoh string = "22222222222"
	var contohKtp NoKTP = NoKTP(contoh) // lakukan konversi tipe data

	fmt.Println(contohKtp)
}
