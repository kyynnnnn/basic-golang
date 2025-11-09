package main

import "fmt"

func main() {
	// counter := 1

	// for counter <= 10 {
	// 	fmt.Println("Perulangan ke ", counter)
	// 	counter++
	// }

	// cara paling umum
	for counter := 1; counter <= 10; counter++ {
		fmt.Println("Perulangan ke ", counter)
	}

	fmt.Println("Perulangan Selesai")

	// data collection
	// manual
	names := []string{"Kurosaki", "Ichigo", "Bankai"}

	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}

	// menggunakan for range
	for index, name := range names {
		fmt.Println("Index", index, "=", name)
	}

	// jika ingin tampilkan data saja, tanpa menampilkan index nya, ganti dengan tanda _
	for _, name := range names {
		fmt.Println(name)
	}
}
