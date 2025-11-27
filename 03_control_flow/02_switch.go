//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"time"
)

func main() {
	// Basic Switch
	fmt.Println("=== Basic Switch ===")

	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	default:
		fmt.Println("Invalid day")
	}

	// Multiple Cases
	fmt.Println("\n=== Multiple Cases ===")

	char := 'e'
	switch char {
	case 'a', 'e', 'i', 'o', 'u':
		fmt.Printf("%c is a vowel\n", char)
	default:
		fmt.Printf("%c is a consonant\n", char)
	}

	// Switch with Expressions
	fmt.Println("\n=== Switch with Expressions ===")

	score := 85
	switch {
	case score >= 90:
		fmt.Println("Grade: A")
	case score >= 80:
		fmt.Println("Grade: B")
	case score >= 70:
		fmt.Println("Grade: C")
	case score >= 60:
		fmt.Println("Grade: D")
	default:
		fmt.Println("Grade: F")
	}

	// Switch with Initialization
	fmt.Println("\n=== Switch with Initialization ===")

	switch hour := time.Now().Hour(); {
	case hour < 12:
		fmt.Println("Good morning!")
	case hour < 17:
		fmt.Println("Good afternoon!")
	case hour < 21:
		fmt.Println("Good evening!")
	default:
		fmt.Println("Good night!")
	}

	// Type Switch (for interfaces)
	fmt.Println("\n=== Type Switch ===")

	var value interface{} = 42

	switch v := value.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	case float64:
		fmt.Printf("Float: %.2f\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}

	// Test with different types
	testTypeSwitch("Hello")
	testTypeSwitch(3.14)
	testTypeSwitch(true)
	testTypeSwitch([]int{1, 2, 3})

	// Fallthrough (rare in Go)
	fmt.Println("\n=== Fallthrough ===")

	num := 3
	switch num {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("Two")
	case 3:
		fmt.Println("Three")
		fallthrough // Executes next case regardless
	case 4:
		fmt.Println("Four or came from three")
	default:
		fmt.Println("Other")
	}

	// Practical Examples
	fmt.Println("\n=== Practical Example: HTTP Status Codes ===")

	statusCode := 404
	switch statusCode {
	case 200:
		fmt.Println("OK")
	case 201:
		fmt.Println("Created")
	case 400:
		fmt.Println("Bad Request")
	case 401:
		fmt.Println("Unauthorized")
	case 403:
		fmt.Println("Forbidden")
	case 404:
		fmt.Println("Not Found")
	case 500:
		fmt.Println("Internal Server Error")
	default:
		fmt.Println("Unknown Status")
	}

	// Example: Season detector
	fmt.Println("\n=== Practical Example: Season ===")

	month := 7
	switch month {
	case 12, 1, 2:
		fmt.Println("Winter")
	case 3, 4, 5:
		fmt.Println("Spring")
	case 6, 7, 8:
		fmt.Println("Summer")
	case 9, 10, 11:
		fmt.Println("Fall")
	default:
		fmt.Println("Invalid month")
	}

	// Example: Calculator
	fmt.Println("\n=== Practical Example: Calculator ===")

	operator := "+"
	a, b := 10, 5

	switch operator {
	case "+":
		fmt.Printf("%d + %d = %d\n", a, b, a+b)
	case "-":
		fmt.Printf("%d - %d = %d\n", a, b, a-b)
	case "*":
		fmt.Printf("%d * %d = %d\n", a, b, a*b)
	case "/":
		if b != 0 {
			fmt.Printf("%d / %d = %d\n", a, b, a/b)
		} else {
			fmt.Println("Cannot divide by zero")
		}
	default:
		fmt.Println("Unknown operator")
	}
}

func testTypeSwitch(value interface{}) {
	switch v := value.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	case float64:
		fmt.Printf("Float: %.2f\n", v)
	default:
		fmt.Printf("Other type: %T\n", v)
	}
}
