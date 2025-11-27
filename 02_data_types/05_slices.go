//go:build ignore
// +build ignore

package main

import "fmt"

func main() {
	// Slice Basics - Dynamic arrays
	fmt.Println("=== Slice Declaration ===")

	// Method 1: Using make (most common for empty slices)
	numbers := make([]int, 5) // length 5, initialized with zeros
	fmt.Println("Made slice:", numbers)
	fmt.Println("Length:", len(numbers))
	fmt.Println("Capacity:", cap(numbers))

	// Method 2: Slice literal
	fruits := []string{"apple", "banana", "orange"}
	fmt.Println("\nFruits:", fruits)

	// Method 3: From array
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4] // Creates slice from index 1 to 3 (4 is exclusive)
	fmt.Println("\nSlice from array:", slice)

	// Nil slice
	var nilSlice []int
	fmt.Println("Nil slice:", nilSlice)
	fmt.Println("Is nil:", nilSlice == nil)

	// Adding Elements - append
	fmt.Println("\n=== Append (Adding Elements) ===")

	var colors []string
	fmt.Println("Empty:", colors)

	colors = append(colors, "red")
	fmt.Println("After adding red:", colors)

	colors = append(colors, "green", "blue")
	fmt.Println("After adding green and blue:", colors)

	moreColors := []string{"yellow", "purple"}
	colors = append(colors, moreColors...) // Append another slice
	fmt.Println("After adding more colors:", colors)

	// Accessing and Modifying
	fmt.Println("\n=== Accessing and Modifying ===")

	scores := []int{90, 85, 92, 78, 88}
	fmt.Println("Scores:", scores)
	fmt.Println("First score:", scores[0])
	fmt.Println("Last score:", scores[len(scores)-1])

	scores[1] = 95
	fmt.Println("After modification:", scores)

	// Slicing Operations
	fmt.Println("\n=== Slicing Operations ===")

	nums := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println("Original:", nums)

	fmt.Println("nums[2:5]:", nums[2:5]) // Index 2 to 4
	fmt.Println("nums[:4]:", nums[:4])   // Start to index 3
	fmt.Println("nums[6:]:", nums[6:])   // Index 6 to end
	fmt.Println("nums[:]:", nums[:])     // Entire slice

	// Length and Capacity
	fmt.Println("\n=== Length and Capacity ===")

	s := make([]int, 3, 5) // length 3, capacity 5
	fmt.Printf("Length: %d, Capacity: %d, Slice: %v\n", len(s), cap(s), s)

	s = append(s, 10)
	fmt.Printf("After append: Length: %d, Capacity: %d, Slice: %v\n", len(s), cap(s), s)

	s = append(s, 20)
	fmt.Printf("After append: Length: %d, Capacity: %d, Slice: %v\n", len(s), cap(s), s)

	s = append(s, 30) // Exceeds capacity, creates new underlying array
	fmt.Printf("After exceed: Length: %d, Capacity: %d, Slice: %v\n", len(s), cap(s), s)

	// Iterating Over Slices
	fmt.Println("\n=== Iterating Over Slices ===")

	languages := []string{"Go", "Python", "JavaScript", "Rust"}

	// With index
	for i, lang := range languages {
		fmt.Printf("%d: %s\n", i, lang)
	}

	// Without index
	fmt.Println("\nJust values:")
	for _, lang := range languages {
		fmt.Println("-", lang)
	}

	// Copy Slices
	fmt.Println("\n=== Copying Slices ===")

	source := []int{1, 2, 3, 4, 5}
	dest := make([]int, len(source))
	copy(dest, source)

	fmt.Println("Source:", source)
	fmt.Println("Destination:", dest)

	dest[0] = 99
	fmt.Println("After modifying dest:")
	fmt.Println("Source:", source)
	fmt.Println("Destination:", dest)

	// Removing Elements
	fmt.Println("\n=== Removing Elements ===")

	items := []string{"a", "b", "c", "d", "e"}
	fmt.Println("Original:", items)

	// Remove element at index 2 ("c")
	index := 2
	items = append(items[:index], items[index+1:]...)
	fmt.Println("After removing index 2:", items)

	// Multi-dimensional Slices
	fmt.Println("\n=== Multi-dimensional Slices ===")

	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	fmt.Println("Matrix:", matrix)
	fmt.Println("Element [1][2]:", matrix[1][2])

	// Practical Example
	fmt.Println("\n=== Practical Example: Shopping Cart ===")

	cart := []string{}
	cart = append(cart, "Laptop")
	cart = append(cart, "Mouse", "Keyboard")

	fmt.Println("Cart:", cart)
	fmt.Printf("Items in cart: %d\n", len(cart))

	for i, item := range cart {
		fmt.Printf("%d. %s\n", i+1, item)
	}
}
