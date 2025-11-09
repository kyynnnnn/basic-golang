package main

import "fmt"

func main() {
	name := "Edi"

	switch name {
	case "Eko":
		fmt.Println("Halo Eko!")
	case "Edi":
		fmt.Println("Halo Edi!")
	default:
		fmt.Println("Halo, Selamat Datang")
	}

	// switch short statement
	switch length := len(name); length > 5 {
	case true:
		fmt.Println("Nama terlalu panjang")
	case false:
		fmt.Println("Nama sudah benar")
	}

	// switch tanpa expression
	name = "MulyonoMulyonoMulyono"
	length := len(name)

	switch {
	case length > 10:
		fmt.Println("Nama terlalu panjang")
	case length > 5:
		fmt.Println("Nama lumayan panjang")
	default:
		fmt.Println("Nama sudah benar")
	}
}
