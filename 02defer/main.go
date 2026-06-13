package main

import (
	"fmt"
)

// This is reg defere and stacking of defers, used for closing files after all surroundings code executed
func main() {

	fmt.Println("Startng Counting")
	for i := 0; i < 11; i++ {
		defer fmt.Printf("%d ", i)
	}
	fmt.Println("Counting Done")

}
