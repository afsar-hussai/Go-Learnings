package main

// This is an example of same main using different files as function, see about for this
import (
	"fmt"
	"runtime"
)

func testin_switch() {
	fmt.Println("Go is Running")

	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("maxOS")
	case "Linux":
		fmt.Println("Linux")
	default:
		fmt.Printf("%s\n", os)
	}
}
