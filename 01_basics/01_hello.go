//go:build ignore
// +build ignore

package main

import "fmt"

// This is your first Go program!
// Every Go program starts with a package declaration
// "main" is a special package that creates an executable

func main() {
	// fmt.Println prints to the console with a newline
	fmt.Println("Hello, World!")
	fmt.Println("Welcome to Go programming!")

	// fmt.Print doesn't add a newline
	fmt.Print("This is ")
	fmt.Print("on the same line\n")
	// D:\grg\go_basic\01_basics\01_hello.go

	// fmt.Printf allows formatted printing
	name := "Go"
	version := 1.21
	fmt.Printf("I'm learning %s version %.2f\n", name, version)
}
