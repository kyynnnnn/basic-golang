package main

import "fmt"

func getHello(name string) string {
	hello := "Hello " + name

	return hello
}

func main() {
	result := getHello("Ichigo")
	fmt.Println(result)

	// atau mau langsung panggil
	fmt.Println(getHello("Kurosaki"))
}
