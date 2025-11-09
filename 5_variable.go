package main

import "fmt"

func main() {
	var name string

	name = "Kurosaki Ichigo"
	fmt.Println(name)

	name = "Kurosaki Bankai"
	fmt.Println(name)

	// inisialisasi langsung pada variable
	var contoh = "ini contoh variable yang langsung diinisialiasasi"
	fmt.Println(contoh)

	// deklarasi variable baru tanpa menggunakan var
	tanpaVar := "ini merupakan contoh deklarasi variable tanpa menggunakan var"
	fmt.Println(tanpaVar)

	// membuat multiple variable
	var (
		firstName = "Naruto"
		lastName  = "Sasuke"
	)

	fmt.Println(firstName)
	fmt.Println(lastName)
}
