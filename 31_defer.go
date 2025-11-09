package main

import "fmt"

func logging() {
	fmt.Println("Selesai memanggil function")
}

func runApplication() {
	defer logging() // memanggil function tertentu diakhir, tetap menjalankan ini walaupun terjadi error
	fmt.Println("Menjalankan aplikasi")
}

func main() {
	runApplication()
}
