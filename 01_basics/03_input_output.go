//go:build ignore
// +build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// Basic Output
	fmt.Println("=== Basic Output ===")

	// Println - prints with newline
	fmt.Println("Hello, World!")

	// Printf - formatted output
	name := "Alice"
	age := 25
	fmt.Printf("Name: %s, Age: %d\n", name, age)

	// Common format specifiers:
	// %s - string
	// %d - integer
	// %f - float
	// %t - boolean
	// %v - default format
	// %T - type

	score := 95.5
	passed := true
	fmt.Printf("Score: %.1f, Passed: %t\n", score, passed)
	fmt.Printf("Type of score: %T\n", score)

	// Basic Input using fmt.Scan
	fmt.Println("\n=== Basic Input ===")

	var userName string
	fmt.Print("Enter your name: ")
	fmt.Scan(&userName)
	fmt.Printf("Hello, %s!\n", userName)

	// Reading full line with spaces using bufio
	fmt.Println("\n=== Reading Full Lines ===")
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your full name: ")
	fullName, _ := reader.ReadString('\n')
	fmt.Printf("Welcome, %s", fullName)

	// Reading multiple values
	fmt.Println("\n=== Multiple Inputs ===")
	var num1, num2 int
	fmt.Print("Enter two numbers (space separated): ")
	fmt.Scan(&num1, &num2)
	sum := num1 + num2
	fmt.Printf("%d + %d = %d\n", num1, num2, sum)
}
