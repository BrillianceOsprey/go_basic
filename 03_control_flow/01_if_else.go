//go:build ignore
// +build ignore

package main

import "fmt"

func main() {
	// Basic If Statement
	fmt.Println("=== Basic If Statement ===")

	age := 20
	if age >= 18 {
		fmt.Println("You are an adult")
	}

	// If-Else
	fmt.Println("\n=== If-Else ===")

	temperature := 25
	if temperature > 30 {
		fmt.Println("It's hot outside")
	} else {
		fmt.Println("The weather is nice")
	}

	// If-Else If-Else
	fmt.Println("\n=== If-Else If-Else ===")

	score := 85
	if score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 80 {
		fmt.Println("Grade: B")
	} else if score >= 70 {
		fmt.Println("Grade: C")
	} else if score >= 60 {
		fmt.Println("Grade: D")
	} else {
		fmt.Println("Grade: F")
	}

	// If with Initialization Statement
	fmt.Println("\n=== If with Initialization ===")

	// Variable is scoped to the if block
	if num := 10; num%2 == 0 {
		fmt.Printf("%d is even\n", num)
	} else {
		fmt.Printf("%d is odd\n", num)
	}
	// num is not accessible here

	// Practical example
	if length := len("Hello"); length > 3 {
		fmt.Printf("String length %d is greater than 3\n", length)
	}

	// Logical Operators in If
	fmt.Println("\n=== Logical Operators ===")

	userAge := 25
	hasLicense := true

	// AND (&&)
	if userAge >= 18 && hasLicense {
		fmt.Println("You can drive")
	}

	// OR (||)
	isWeekend := false
	isHoliday := true

	if isWeekend || isHoliday {
		fmt.Println("No work today!")
	}

	// NOT (!)
	isRaining := false
	if !isRaining {
		fmt.Println("You don't need an umbrella")
	}

	// Nested If Statements
	fmt.Println("\n=== Nested If Statements ===")

	accountBalance := 5000
	purchaseAmount := 300

	if accountBalance > 0 {
		if accountBalance >= purchaseAmount {
			fmt.Println("Purchase approved")
			fmt.Printf("Remaining balance: $%d\n", accountBalance-purchaseAmount)
		} else {
			fmt.Println("Insufficient funds")
		}
	} else {
		fmt.Println("Account is overdrawn")
	}

	// Complex Conditions
	fmt.Println("\n=== Complex Conditions ===")

	testScore := 75
	attendance := 85

	if testScore >= 70 && attendance >= 80 {
		fmt.Println("You passed the course")
	} else if testScore >= 70 || attendance >= 90 {
		fmt.Println("You need to meet additional requirements")
	} else {
		fmt.Println("You failed the course")
	}

	// Comparing Strings
	fmt.Println("\n=== String Comparison ===")

	username := "admin"
	password := "secret123"

	if username == "admin" && password == "secret123" {
		fmt.Println("Login successful")
	} else {
		fmt.Println("Invalid credentials")
	}

	// Practical Examples
	fmt.Println("\n=== Practical Examples ===")

	// Example 1: Age category
	personAge := 35
	if personAge < 13 {
		fmt.Println("Category: Child")
	} else if personAge < 20 {
		fmt.Println("Category: Teenager")
	} else if personAge < 60 {
		fmt.Println("Category: Adult")
	} else {
		fmt.Println("Category: Senior")
	}

	// Example 2: BMI calculator
	weight := 70.0 // kg
	height := 1.75 // meters
	bmi := weight / (height * height)

	fmt.Printf("\nBMI: %.1f - ", bmi)
	if bmi < 18.5 {
		fmt.Println("Underweight")
	} else if bmi < 25 {
		fmt.Println("Normal weight")
	} else if bmi < 30 {
		fmt.Println("Overweight")
	} else {
		fmt.Println("Obese")
	}

	// Example 3: Leap year check
	year := 2024
	isLeapYear := (year%4 == 0 && year%100 != 0) || (year%400 == 0)

	if isLeapYear {
		fmt.Printf("\n%d is a leap year\n", year)
	} else {
		fmt.Printf("\n%d is not a leap year\n", year)
	}
}
