package main

import "fmt"

func main() {
	// cara biasa
	// var person map[string]string = map[string]string{}
	// person["name"] = "Kurosaki"
	// person["address"] = "Karakura Town"

	// cara yang lebih cepat
	person := map[string]string{
		"name":    "Kurosaki",
		"address": "Karakura Town",
	}

	fmt.Println(person)
	fmt.Println(person["name"])
	fmt.Println(person["address"])

	// function pada map
	book := make(map[string]string)
	book["title"] = "Buku Golang"
	book["author"] = "Eko Kurniawan"
	book["upps"] = "Salah"

	fmt.Println(book)

	delete(book, "upps")

	fmt.Println(book)
}
