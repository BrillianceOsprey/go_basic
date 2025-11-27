//go:build ignore
// +build ignore

package main

import "fmt"

func main() {
	// Traditional For Loop
	fmt.Println("=== Traditional For Loop ===")

	for i := 0; i < 5; i++ {
		fmt.Printf("Iteration %d\n", i)
	}

	// Counting down
	fmt.Println("\nCounting down:")
	for i := 5; i > 0; i-- {
		fmt.Println(i)
	}
	fmt.Println("Blast off!")

	// While-style Loop (Go has no 'while')
	fmt.Println("\n=== While-style Loop ===")

	count := 0
	for count < 5 {
		fmt.Printf("Count: %d\n", count)
		count++
	}

	// Infinite Loop (use with break)
	fmt.Println("\n=== Infinite Loop with Break ===")

	num := 1
	for {
		fmt.Println(num)
		num++
		if num > 5 {
			break
		}
	}

	// Range over Slice
	fmt.Println("\n=== Range over Slice ===")

	fruits := []string{"apple", "banana", "orange", "grape"}

	// With index and value
	for index, fruit := range fruits {
		fmt.Printf("%d: %s\n", index, fruit)
	}

	// Only value
	fmt.Println("\nOnly values:")
	for _, fruit := range fruits {
		fmt.Println("-", fruit)
	}

	// Only index
	fmt.Println("\nOnly indices:")
	for index := range fruits {
		fmt.Println("Index:", index)
	}

	// Range over Map
	fmt.Println("\n=== Range over Map ===")

	ages := map[string]int{
		"Alice":   25,
		"Bob":     30,
		"Charlie": 28,
	}

	for name, age := range ages {
		fmt.Printf("%s is %d years old\n", name, age)
	}

	// Range over String (iterates over runes)
	fmt.Println("\n=== Range over String ===")

	text := "Hello"
	for index, char := range text {
		fmt.Printf("Index %d: %c\n", index, char)
	}

	// Range over Array
	fmt.Println("\n=== Range over Array ===")

	numbers := [5]int{10, 20, 30, 40, 50}
	for i, num := range numbers {
		fmt.Printf("numbers[%d] = %d\n", i, num)
	}

	// Nested Loops
	fmt.Println("\n=== Nested Loops ===")

	// Multiplication table
	fmt.Println("Multiplication Table (1-5):")
	for i := 1; i <= 5; i++ {
		for j := 1; j <= 5; j++ {
			fmt.Printf("%4d", i*j)
		}
		fmt.Println()
	}

	// Pattern printing
	fmt.Println("\nPattern:")
	for i := 1; i <= 5; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print("* ")
		}
		fmt.Println()
	}

	// Skip specific iterations
	fmt.Println("\n=== Skip Even Numbers ===")

	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // Skip even numbers
		}
		fmt.Println(i)
	}

	// Sum calculation
	fmt.Println("\n=== Sum Calculation ===")

	sum := 0
	for i := 1; i <= 100; i++ {
		sum += i
	}
	fmt.Printf("Sum of 1 to 100: %d\n", sum)

	// Factorial
	fmt.Println("\n=== Factorial ===")

	n := 5
	factorial := 1
	for i := 1; i <= n; i++ {
		factorial *= i
	}
	fmt.Printf("Factorial of %d: %d\n", n, factorial)

	// Find in slice
	fmt.Println("\n=== Search in Slice ===")

	names := []string{"Alice", "Bob", "Charlie", "Diana"}
	searchName := "Charlie"
	found := false

	for _, name := range names {
		if name == searchName {
			found = true
			break
		}
	}

	if found {
		fmt.Printf("%s found in the list\n", searchName)
	} else {
		fmt.Printf("%s not found in the list\n", searchName)
	}

	// FizzBuzz
	fmt.Println("\n=== FizzBuzz (1-20) ===")

	for i := 1; i <= 20; i++ {
		if i%15 == 0 {
			fmt.Println("FizzBuzz")
		} else if i%3 == 0 {
			fmt.Println("Fizz")
		} else if i%5 == 0 {
			fmt.Println("Buzz")
		} else {
			fmt.Println(i)
		}
	}

	// 2D Array iteration
	fmt.Println("\n=== 2D Array Iteration ===")

	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	for i, row := range matrix {
		for j, value := range row {
			fmt.Printf("matrix[%d][%d] = %d\n", i, j, value)
		}
	}
}
