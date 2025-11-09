package main

import "fmt"

func sumAll(numbers ...int) int {
	total := 0

	for _, number := range numbers {
		total += number
	}

	return total
}

func main() {
	result := sumAll(10, 10, 10, 10)

	fmt.Println(result)

	// jika argumen dari parameter berupa variable slice, maka dalam pemanggilan wajib menambahkan "..."
	slice := []int{10, 10, 10, 10, 10, 10}
	sliceArgumentParams := sumAll(slice...) // tambahkan "..." saat pemanggilan

	fmt.Println(sliceArgumentParams)
}
