package main

import (
	"belajar-golang-dasar/database"
	_ "belajar-golang-dasar/internal" // tambahkan tanda _ untuk membuat dapat dijalankan, walaupun tidak digunakan secara langsung
	"fmt"
)

func main() {
	fmt.Println(database.GetDatabase())
}
