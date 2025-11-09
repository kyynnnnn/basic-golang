package main

import "fmt"

type Man struct {
	Name string
}

// tambahkan tanda * pada tipe data struct yang ada dalam parameter yang akan dijadikan pointer
func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}

func main() {
	kurosaki := Man{"Kurosaki"}
	kurosaki.Married()

	fmt.Println(kurosaki.Name)
}
