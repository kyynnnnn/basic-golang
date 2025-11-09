package main

import "fmt"

// deklarasi interface
type HasName interface {
	GetName() string
}

func SayHello(value HasName) {
	fmt.Println("Hello", value.GetName())
}

// contoh implementasi dari interface
type Person struct {
	Name string
}

func (person Person) GetName() string {
	return person.Name
}

type Animal struct {
	Name string
}

func (animal Animal) GetName() string {
	return animal.Name
}

func main() {
	person := Person{Name: "Kurosaki"}
	SayHello(person)

	animal := Animal{Name: "Kucing"}
	SayHello(animal)
}
