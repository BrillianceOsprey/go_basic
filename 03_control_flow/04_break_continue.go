//go:build ignore
// +build ignore

package main

import "fmt"

func main() {
	// Break Statement
	fmt.Println("=== Break Statement ===")

	// Break exits the loop immediately
	for i := 1; i <= 10; i++ {
		if i == 5 {
			fmt.Println("Breaking at", i)
			break
		}
		fmt.Println(i)
	}

	// Continue Statement
	fmt.Println("\n=== Continue Statement ===")

	// Continue skips current iteration and moves to next
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // Skip even numbers
		}
		fmt.Println(i)
	}

	// Break in Nested Loops
	fmt.Println("\n=== Break in Nested Loops ===")

	// Break only exits the innermost loop
	for i := 1; i <= 3; i++ {
		fmt.Printf("Outer loop: %d\n", i)
		for j := 1; j <= 3; j++ {
			if j == 2 {
				fmt.Println("  Breaking inner loop")
				break
			}
			fmt.Printf("  Inner loop: %d\n", j)
		}
	}

	// Labels with Break (exit outer loop)
	fmt.Println("\n=== Labels with Break ===")

outer:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Printf("i=%d, j=%d\n", i, j)
			if i == 2 && j == 2 {
				fmt.Println("Breaking outer loop")
				break outer
			}
		}
	}

	// Continue in Nested Loops
	fmt.Println("\n=== Continue in Nested Loops ===")

	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if j == 2 {
				continue // Skip j=2 in inner loop
			}
			fmt.Printf("i=%d, j=%d\n", i, j)
		}
	}

	// Labels with Continue
	fmt.Println("\n=== Labels with Continue ===")

outerLoop:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if j == 2 {
				fmt.Printf("Skipping i=%d, j=%d\n", i, j)
				continue outerLoop
			}
			fmt.Printf("i=%d, j=%d\n", i, j)
		}
	}

	// Practical Example: Search with Break
	fmt.Println("\n=== Practical: Find First Negative ===")

	numbers := []int{5, 3, 8, -2, 9, -5, 1}
	foundNegative := false

	for i, num := range numbers {
		if num < 0 {
			fmt.Printf("First negative number %d found at index %d\n", num, i)
			foundNegative = true
			break
		}
	}

	if !foundNegative {
		fmt.Println("No negative numbers found")
	}

	// Practical Example: Skip Invalid Data
	fmt.Println("\n=== Practical: Process Valid Data Only ===")

	scores := []int{95, -1, 87, 0, 92, -5, 78}
	validScores := []int{}

	for _, score := range scores {
		if score < 0 {
			fmt.Printf("Skipping invalid score: %d\n", score)
			continue
		}
		validScores = append(validScores, score)
	}

	fmt.Println("Valid scores:", validScores)

	// Practical Example: Early Exit on Condition
	fmt.Println("\n=== Practical: Login Attempts ===")

	maxAttempts := 3
	correctPassword := "secret123"

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		fmt.Printf("Attempt %d of %d\n", attempt, maxAttempts)

		// Simulating password check
		enteredPassword := "wrong"
		if attempt == 2 {
			enteredPassword = "secret123"
		}

		if enteredPassword == correctPassword {
			fmt.Println("Login successful!")
			break
		}

		if attempt == maxAttempts {
			fmt.Println("Maximum attempts reached. Account locked.")
		} else {
			fmt.Println("Incorrect password. Try again.")
		}
	}

	// Practical Example: Skip Weekends
	fmt.Println("\n=== Practical: Work Days Only ===")

	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

	fmt.Println("Work days:")
	for _, day := range days {
		if day == "Saturday" || day == "Sunday" {
			continue
		}
		fmt.Println("-", day)
	}

	// Practical Example: Find Pair Sum
	fmt.Println("\n=== Practical: Find Pair with Target Sum ===")

	nums := []int{2, 7, 11, 15}
	target := 9
	pairFound := false

outerSearch:
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				fmt.Printf("Pair found: %d + %d = %d\n", nums[i], nums[j], target)
				pairFound = true
				break outerSearch
			}
		}
	}

	if !pairFound {
		fmt.Println("No pair found")
	}

	// Infinite loop with break
	fmt.Println("\n=== Practical: Counter with Break ===")

	counter := 0
	for {
		counter++
		fmt.Println("Count:", counter)

		if counter >= 5 {
			fmt.Println("Counter reached limit, exiting")
			break
		}
	}
}
