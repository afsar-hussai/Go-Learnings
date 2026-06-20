package main

import (
	"fmt"
)

type Dog struct {
	name string
}

type Car struct {
	brand string
	speed int
}

// for dog

func (d Dog) makeSound() string {
	return d.name + " sounds Wooof"
}

func (c Car) makeSound() string {
	return c.brand + " sounds vrooom"
}

type listens interface {
	makeSound() string
}

func LetItSounds(s listens) {
	fmt.Println(s.makeSound())
}

func main() {
	fmt.Println("---------------Main Starts here-----------------")
	dog1 := Dog{name: "bull dog"}
	car1 := Car{brand: "Rolls Royce", speed: 2354}

	LetItSounds(dog1)
	LetItSounds(car1)

}
