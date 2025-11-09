package main

import "fmt"

type Blacklist func(string) bool

func registerUser(name string, blacklist Blacklist) {
	if blacklist(name) {
		fmt.Println("You are blocked", name)
	} else {
		fmt.Println("Welcome", name)
	}
}

func main() {
	blacklist := func(name string) bool {
		return name == "anjing"
	}

	registerUser("kurosaki", blacklist)

	// atau langsung dibuat dalam bentuk parameter argumen saat pemanggilan
	registerUser("anjing", func(s string) bool {
		return s == "anjing"
	})
}
