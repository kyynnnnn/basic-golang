package main

import "fmt"

func endApplication() {
	fmt.Println("End of application")

	message := recover()
	fmt.Println("Terjadi error", message)
}

func runAppli(error bool) {
	defer endApplication()

	if error {
		panic("Error catched")
	}
}

func main() {
	runAppli(true)

	fmt.Println("This is main program")
}
