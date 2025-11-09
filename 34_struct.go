package main

import "fmt"

type Customer struct {
	Name    string
	Address string
	Age     int
}

// buat struct method
func (customer Customer) sayHello(name string) {
	fmt.Println("Hello", name, "my name is", customer.Name)
}

func main() {
	var ichigo Customer

	ichigo.Name = "Kurosaki Ichigo"
	ichigo.Address = "Soul Society"
	ichigo.Age = 1000

	fmt.Println(ichigo)
	fmt.Println(ichigo.Name)
	fmt.Println(ichigo.Address)
	fmt.Println(ichigo.Age)

	// struct literals -> cara lain membuat data dari struct
	// cara 1
	naruto := Customer{
		Name:    "Naruto",
		Address: "Konoha",
		Age:     500,
	}

	fmt.Println(naruto)

	// cara 2
	budi := Customer{
		"Budi",
		"Indonesia",
		20,
	}

	fmt.Println(budi)

	// panggil struct method, harus bikin objeknya juga
	sasuke := Customer{"Sasuke", "Konoha", 20}
	fmt.Println(sasuke)

	// proses panggil method nya
	sasuke.sayHello("Naruto")
}
