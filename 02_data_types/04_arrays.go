//go:build ignore
// +build ignore

package main

import "fmt"

func main() {
	// Array Declaration
	fmt.Println("=== Array Declaration ===")

	// Method 1: Declare with size and type
	var numbers [5]int
	fmt.Println("Empty array:", numbers) // [0 0 0 0 0]

	// Method 2: Declare and initialize
	var fruits [3]string = [3]string{"apple", "banana", "orange"}
	fmt.Println("Fruits array:", fruits)

	// Method 3: Short declaration
	colors := [4]string{"red", "green", "blue", "yellow"}
	fmt.Println("Colors array:", colors)

	// Method 4: Let compiler count the size
	weekdays := [...]string{"Mon", "Tue", "Wed", "Thu", "Fri"}
	fmt.Println("Weekdays:", weekdays)
	fmt.Println("Length:", len(weekdays))

	// Accessing Elements
	fmt.Println("\n=== Accessing Elements ===")

	scores := [5]int{90, 85, 92, 78, 88}
	fmt.Println("First score:", scores[0])
	fmt.Println("Third score:", scores[2])
	fmt.Println("Last score:", scores[4])

	// Modifying Elements
	fmt.Println("\n=== Modifying Elements ===")

	fmt.Println("Before:", scores)
	scores[1] = 95 // Change second element
	fmt.Println("After:", scores)

	// Array Length
	fmt.Println("\n=== Array Length ===")

	numbers2 := [7]int{10, 20, 30, 40, 50, 60, 70}
	fmt.Println("Array:", numbers2)
	fmt.Println("Length:", len(numbers2))

	// Iterating Over Arrays
	fmt.Println("\n=== Iterating with for loop ===")

	names := [4]string{"Alice", "Bob", "Charlie", "Diana"}

	// Method 1: Traditional for loop
	for i := 0; i < len(names); i++ {
		fmt.Printf("Index %d: %s\n", i, names[i])
	}

	// Method 2: Range (recommended)
	fmt.Println("\n=== Iterating with range ===")
	for index, name := range names {
		fmt.Printf("%d: %s\n", index, name)
	}

	// If you don't need the index
	fmt.Println("\nJust values:")
	for _, name := range names {
		fmt.Println(name)
	}

	// Multi-dimensional Arrays
	fmt.Println("\n=== Multi-dimensional Arrays ===")

	// 2D array (matrix)
	var matrix [2][3]int = [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}

	fmt.Println("Matrix:", matrix)
	fmt.Println("Element at [0][1]:", matrix[0][1]) // 2
	fmt.Println("Element at [1][2]:", matrix[1][2]) // 6

	// Iterating over 2D array
	fmt.Println("\nMatrix elements:")
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[i]); j++ {
			fmt.Printf("matrix[%d][%d] = %d\n", i, j, matrix[i][j])
		}
	}

	// Array Comparison
	fmt.Println("\n=== Array Comparison ===")

	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	arr3 := [3]int{1, 2, 4}

	fmt.Println("arr1 == arr2:", arr1 == arr2) // true
	fmt.Println("arr1 == arr3:", arr1 == arr3) // false

	// Arrays are fixed size
	fmt.Println("\n=== Important Notes ===")
	fmt.Println("- Arrays have fixed size (cannot grow or shrink)")
	fmt.Println("- Size is part of the array's type")
	fmt.Println("- [3]int and [4]int are different types")
	fmt.Println("- For dynamic size, use slices (next lesson)")
}
