package main

import (
	"fmt"
)

type Human struct {
	Name, LastName string
}

func (h Human) Speak() {
	fmt.Printf("%s %s, hello man!\n", h.Name, h.LastName)
}

type Action struct {
	Human
	Work bool
}

func main() {
	people := Action{
		Human: Human{Name: "Nik", LastName: "Cool"},
		Work:  true,
	}
	people.Speak()
	fmt.Println(people.Name + ", how are you?")
}
