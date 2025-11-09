package main

import "fmt"

func random() any {
	return "OK"
}

func main() {
	var result any = random()
	// var resultString string = result.(string)
	// fmt.Println(resultString)

	// // jika salah dalam melakukan konversi ke tipe yang tidak sesuai, maka akan terjadi panic
	// var resultInt int = result.(int) // terjadi panic
	// fmt.Println(resultInt)

	// cara yang aman adalah dengan melakukan pengecekan terlebih dahulu
	switch value := result.(type) {
	case string:
		fmt.Println("string", value)
	case int:
		fmt.Println("int", value)
	default:
		fmt.Println("Unknown", value)
	}
}
