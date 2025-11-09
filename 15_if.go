package main

import "fmt"

func main() {
	name := "Mulyono"

	if name == "Eko" {
		fmt.Println("Apa Kabar Eko")
	} else if name == "Edi" {
		fmt.Println("Apa Kabar Edi")
	} else if name == "Mulyono" {
		fmt.Println("Apa Kabar Mulyono")
	} else {
		fmt.Println("Halo, Selamat Datang")
	}

	// if short statement
	if length := len(name); length > 5 {
		fmt.Println("Nama terlalu panjang")
	} else {
		fmt.Println("Nama sudah benar")
	}
}
