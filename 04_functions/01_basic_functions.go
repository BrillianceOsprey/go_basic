//go:build ignore
// +build ignore

package main

import "fmt"

// Basic function with no parameters and no return
func sayHello() {
	fmt.Println("Hello, World!")
}

// Function with parameters
func greet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// Function with return value
func add(a int, b int) int {
	return a + b
}

// Shortened parameter syntax (same type)
func multiply(a, b int) int {
	return a * b
}

// Function with multiple parameters of different types
func displayInfo(name string, age int, score float64) {
	fmt.Printf("Name: %s, Age: %d, Score: %.2f\n", name, age, score)
}

func main() {
	// Calling functions
	fmt.Println("=== Basic Function Calls ===")

	sayHello()
	greet("Alice")
	greet("Bob")

	// Using return values
	fmt.Println("\n=== Functions with Return Values ===")

	sum := add(5, 3)
	fmt.Println("5 + 3 =", sum)

	// Direct usage
	fmt.Println("10 * 4 =", multiply(10, 4))

	// Multiple parameters
	fmt.Println("\n=== Multiple Parameters ===")
	displayInfo("Charlie", 25, 95.5)
	displayInfo("Diana", 30, 88.3)

	// Calling custom functions
	result := square(7)
	fmt.Printf("Square of 7: %d\n", result)

	isEven := checkEven(10)
	fmt.Printf("Is 10 even? %t\n", isEven)

	grade := getGrade(85)
	fmt.Printf("Grade for 85: %s\n", grade)

	// Practical examples
	fmt.Println("\n=== Practical Examples ===")

	area := calculateRectangleArea(5.0, 3.0)
	fmt.Printf("Rectangle area: %.2f\n", area)

	circumference := calculateCircleCircumference(7.0)
	fmt.Printf("Circle circumference: %.2f\n", circumference)

	fmt.Println("Max of 10 and 25:", max(10, 25))
	fmt.Println("Min of 10 and 25:", min(10, 25))
}

// Square function
func square(n int) int {
	return n * n
}

// Check if number is even
func checkEven(n int) bool {
	return n%2 == 0
}

// Get grade based on score
func getGrade(score int) string {
	if score >= 90 {
		return "A"
	} else if score >= 80 {
		return "B"
	} else if score >= 70 {
		return "C"
	} else if score >= 60 {
		return "D"
	}
	return "F"
}

// Calculate rectangle area
func calculateRectangleArea(length, width float64) float64 {
	return length * width
}

// Calculate circle circumference
func calculateCircleCircumference(radius float64) float64 {
	const pi = 3.14159
	return 2 * pi * radius
}

// Find maximum
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Find minimum
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
