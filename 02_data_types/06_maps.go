//go:build ignore
// +build ignore

package main

import "fmt"

func main() {
	// Map Declaration
	fmt.Println("=== Map Declaration ===")

	// Method 1: Using make
	ages := make(map[string]int)
	ages["Alice"] = 25
	ages["Bob"] = 30
	ages["Charlie"] = 28

	fmt.Println("Ages:", ages)

	// Method 2: Map literal
	scores := map[string]int{
		"Math":    95,
		"English": 88,
		"Science": 92,
	}
	fmt.Println("Scores:", scores)

	// Nil map
	var nilMap map[string]int
	fmt.Println("Nil map:", nilMap)
	fmt.Println("Is nil:", nilMap == nil)
	// nilMap["key"] = 1  // This would cause a panic!

	// Accessing Values
	fmt.Println("\n=== Accessing Values ===")

	capitals := map[string]string{
		"USA":    "Washington D.C.",
		"UK":     "London",
		"France": "Paris",
		"Japan":  "Tokyo",
	}

	fmt.Println("Capital of France:", capitals["France"])
	fmt.Println("Capital of Japan:", capitals["Japan"])

	// Accessing non-existent key returns zero value
	fmt.Println("Capital of Germany:", capitals["Germany"]) // ""

	// Checking if key exists
	fmt.Println("\n=== Checking Key Existence ===")

	value, exists := capitals["France"]
	if exists {
		fmt.Printf("France's capital is %s\n", value)
	}

	value2, exists2 := capitals["Germany"]
	if exists2 {
		fmt.Printf("Germany's capital is %s\n", value2)
	} else {
		fmt.Println("Germany not found in map")
	}

	// Adding and Updating
	fmt.Println("\n=== Adding and Updating ===")

	prices := map[string]float64{
		"apple":  1.50,
		"banana": 0.75,
	}

	fmt.Println("Original:", prices)

	// Add new item
	prices["orange"] = 2.00
	fmt.Println("After adding orange:", prices)

	// Update existing item
	prices["apple"] = 1.75
	fmt.Println("After updating apple:", prices)

	// Deleting Elements
	fmt.Println("\n=== Deleting Elements ===")

	students := map[string]int{
		"Alice":   20,
		"Bob":     21,
		"Charlie": 22,
		"Diana":   20,
	}

	fmt.Println("Before delete:", students)
	delete(students, "Bob")
	fmt.Println("After deleting Bob:", students)

	// Deleting non-existent key is safe (no error)
	delete(students, "Eve")
	fmt.Println("After deleting Eve (doesn't exist):", students)

	// Iterating Over Maps
	fmt.Println("\n=== Iterating Over Maps ===")

	colors := map[string]string{
		"red":   "#FF0000",
		"green": "#00FF00",
		"blue":  "#0000FF",
	}

	// Iterate over key-value pairs
	fmt.Println("Colors and hex codes:")
	for color, hex := range colors {
		fmt.Printf("%s: %s\n", color, hex)
	}

	// Just keys
	fmt.Println("\nJust keys:")
	for color := range colors {
		fmt.Println(color)
	}

	// Map Length
	fmt.Println("\n=== Map Length ===")

	inventory := map[string]int{
		"laptops": 15,
		"phones":  30,
		"tablets": 20,
	}

	fmt.Printf("Inventory has %d items\n", len(inventory))

	// Maps with Different Types
	fmt.Println("\n=== Different Key/Value Types ===")

	// Integer keys
	grades := map[int]string{
		90: "A",
		80: "B",
		70: "C",
		60: "D",
	}
	fmt.Println("Grades:", grades)

	// Struct values
	type Person struct {
		Name string
		Age  int
	}

	people := map[int]Person{
		1: {"Alice", 25},
		2: {"Bob", 30},
		3: {"Charlie", 28},
	}
	fmt.Println("People:", people)
	fmt.Println("Person 2:", people[2])

	// Nested Maps
	fmt.Println("\n=== Nested Maps ===")

	employees := map[string]map[string]string{
		"Alice": {
			"position": "Engineer",
			"level":    "Senior",
		},
		"Bob": {
			"position": "Designer",
			"level":    "Junior",
		},
	}

	fmt.Println("Alice's position:", employees["Alice"]["position"])
	fmt.Println("Bob's level:", employees["Bob"]["level"])

	// Practical Example: Word Counter
	fmt.Println("\n=== Practical Example: Word Counter ===")

	text := "hello world hello go world world"
	words := []string{"hello", "world", "hello", "go", "world", "world"}

	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++
	}

	fmt.Println("Word frequencies:")
	for word, count := range wordCount {
		fmt.Printf("%s: %d times\n", word, count)
	}

	// Map Notes
	fmt.Println("\n=== Important Notes ===")
	fmt.Println("- Maps are unordered (iteration order is random)")
	fmt.Println("- Keys must be comparable types")
	fmt.Println("- Maps are reference types")
	fmt.Println("- Zero value of map is nil")
	fmt.Println("- Must initialize before use (with make or literal)")
}
