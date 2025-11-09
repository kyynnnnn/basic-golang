package main

import "fmt"

func main() {
	counter := 0

	// misalkan ada banyak kode disini

	increment := func() {
		fmt.Println("increment")
		counter++
	}

	// misalkan ada banyak kode disini

	increment()
	increment()
	increment()

	// maka value dari variable counter akan ikut berubah
	fmt.Println(counter)
}
