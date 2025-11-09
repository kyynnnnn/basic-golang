package main

import "fmt"

func main() {
	var names [3]string // deklarasi array

	// isi nilai pada index array
	names[0] = "Kurosaki"
	names[1] = "Ichigo"
	names[2] = "Bankai"

	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])

	// buat array secara langsung
	var values = [3]int{
		90,
		80,
		95,
	}

	fmt.Println(values)
	fmt.Println(values[0])
	fmt.Println(values[1])
	fmt.Println(values[2])

	// function array dan buat array tanpa deklarasi index di awal, gunakan [...]
	var nilai = [...]int{
		100,
		90,
		80,
		70,
		60,
	}

	fmt.Println(nilai)
	fmt.Println(len(nilai))

	nilai[0] = 110
	fmt.Println(nilai)
}
