package main

import "fmt"

func getFullName() (string, string) {
	return "Kurosaki", "Ichigo"
}

func main() {
	// firstName, lastName := getFullName()
	// fmt.Println(firstName, lastName)

	// jika hanya ingin mengambil satu saja, gunakan/ganti dengan tanda _ pada salah satunya
	firstName, _ := getFullName()
	fmt.Println(firstName)
}
