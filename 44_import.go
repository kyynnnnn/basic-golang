package main

import (
	"belajar-golang-dasar/helper"
	"fmt"
)

func main() {
	result := helper.SayHello("Kurosaki")
	fmt.Println(result)

	fmt.Println(helper.Application)
	// fmt.Println(helper.version)    // tidak bisa diakses karena tidak diawali dengan huruf besar
	// fmt.Println(helper.sayGoodBye) // tidak bisa diakses karena tidak diawali dengan huruf besar
}
