//go:build ignore
// +build ignore

package main

import "fmt"

func main() {
	// Variable Declaration Methods

	// 1. Using var keyword with type
	var name string = "John"
	var age int = 25
	fmt.Println("Name:", name, "Age:", age)

	// 2. Type inference - Go infers the type
	var city = "New York"
	var temperature = 72.5
	fmt.Println("City:", city, "Temperature:", temperature)

	// 3. Short declaration (most common) - only inside functions
	country := "USA"
	population := 331000000
	fmt.Println("Country:", country, "Population:", population)

	// 4. Multiple variables at once
	var x, y, z int = 1, 2, 3
	fmt.Println("x:", x, "y:", y, "z:", z)

	a, b := 10, 20
	fmt.Println("a:", a, "b:", b)

	// 5. Variable block declaration
	var (
		firstName string = "Alice"
		lastName  string = "Smith"
		userAge   int    = 30
	)
	fmt.Printf("User: %s %s, Age: %d\n", firstName, lastName, userAge)

	// Constants - cannot be changed
	const PI = 3.14159
	const CompanyName = "TechCorp"
	fmt.Println("PI:", PI)
	fmt.Println("Company:", CompanyName)

	// Multiple constants
	const (
		StatusOK    = 200
		StatusError = 500
	)
	fmt.Println("HTTP OK:", StatusOK)

	// Zero values - uninitialized variables get default values
	var emptyString string // ""
	var emptyInt int       // 0
	var emptyBool bool     // false
	var emptyFloat float64 // 0.0
	fmt.Printf("Zero values - String: '%s', Int: %d, Bool: %t, Float: %.1f\n",
		emptyString, emptyInt, emptyBool, emptyFloat)
}
