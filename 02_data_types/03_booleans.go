//go:build ignore
// +build ignore

package main

import "fmt"

func main() {
	// Boolean Basics
	fmt.Println("=== Boolean Basics ===")

	var isActive bool = true
	var isComplete bool = false

	fmt.Println("isActive:", isActive)
	fmt.Println("isComplete:", isComplete)

	// Boolean default value
	var defaultBool bool
	fmt.Println("Default boolean value:", defaultBool) // false

	// Comparison Operators (return boolean)
	fmt.Println("\n=== Comparison Operators ===")

	x, y := 10, 20

	fmt.Printf("%d == %d: %t\n", x, y, x == y) // Equal
	fmt.Printf("%d != %d: %t\n", x, y, x != y) // Not equal
	fmt.Printf("%d < %d: %t\n", x, y, x < y)   // Less than
	fmt.Printf("%d <= %d: %t\n", x, y, x <= y) // Less than or equal
	fmt.Printf("%d > %d: %t\n", x, y, x > y)   // Greater than
	fmt.Printf("%d >= %d: %t\n", x, y, x >= y) // Greater than or equal

	// Logical Operators
	fmt.Println("\n=== Logical Operators ===")

	a, b := true, false

	// AND (&&) - both must be true
	fmt.Printf("%t && %t = %t\n", a, a, a && a) // true
	fmt.Printf("%t && %t = %t\n", a, b, a && b) // false

	// OR (||) - at least one must be true
	fmt.Printf("%t || %t = %t\n", a, b, a || b) // true
	fmt.Printf("%t || %t = %t\n", b, b, b || b) // false

	// NOT (!) - inverts the value
	fmt.Printf("!%t = %t\n", a, !a) // false
	fmt.Printf("!%t = %t\n", b, !b) // true

	// Practical Examples
	fmt.Println("\n=== Practical Examples ===")

	age := 25
	hasLicense := true

	canDrive := age >= 18 && hasLicense
	fmt.Printf("Can drive (age: %d, has license: %t): %t\n", age, hasLicense, canDrive)

	temperature := 75
	isComfortable := temperature >= 68 && temperature <= 78
	fmt.Printf("Temperature %d°F is comfortable: %t\n", temperature, isComfortable)

	// Complex conditions
	score := 85
	passGrade := 60
	honorsGrade := 90

	passed := score >= passGrade
	honors := score >= honorsGrade
	needsImprovement := score < passGrade

	fmt.Printf("\nScore: %d\n", score)
	fmt.Println("Passed:", passed)
	fmt.Println("Honors:", honors)
	fmt.Println("Needs improvement:", needsImprovement)

	// Truth table
	fmt.Println("\n=== Truth Table ===")
	fmt.Println("A     | B     | A && B | A || B")
	fmt.Println("------|-------|--------|-------")
	fmt.Printf("%-5t | %-5t | %-6t | %t\n", true, true, true && true, true || true)
	fmt.Printf("%-5t | %-5t | %-6t | %t\n", true, false, true && false, true || false)
	fmt.Printf("%-5t | %-5t | %-6t | %t\n", false, true, false && true, false || true)
	fmt.Printf("%-5t | %-5t | %-6t | %t\n", false, false, false && false, false || false)
}
