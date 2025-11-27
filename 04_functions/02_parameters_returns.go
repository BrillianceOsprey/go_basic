//go:build ignore
// +build ignore

package main

import "fmt"

// Function returning a value
func double(n int) int {
	return n * 2
}

// Function with multiple parameters
func calculateBMI(weight, height float64) float64 {
	return weight / (height * height)
}

// Function returning multiple values
func divideNumbers(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

// Multiple return values - swap
func swap(a, b string) (string, string) {
	return b, a
}

// Multiple return values - practical
func getMinMax(numbers []int) (int, int) {
	if len(numbers) == 0 {
		return 0, 0
	}

	min := numbers[0]
	max := numbers[0]

	for _, num := range numbers {
		if num < min {
			min = num
		}
		if num > max {
			max = num
		}
	}

	return min, max
}

// Named return values
func calculate(a, b int) (sum int, product int) {
	sum = a + b
	product = a * b
	return // Naked return
}

// Named return values with logic
func divide(a, b int) (quotient, remainder int) {
	quotient = a / b
	remainder = a % b
	return
}

func main() {
	// Single return value
	fmt.Println("=== Single Return Value ===")

	result := double(5)
	fmt.Println("Double of 5:", result)

	bmi := calculateBMI(70, 1.75)
	fmt.Printf("BMI: %.2f\n", bmi)

	// Multiple return values
	fmt.Println("\n=== Multiple Return Values ===")

	quotient, err := divideNumbers(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", quotient)
	}

	// Error case
	_, err = divideNumbers(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// Swap example
	x, y := "hello", "world"
	fmt.Printf("Before: x=%s, y=%s\n", x, y)
	x, y = swap(x, y)
	fmt.Printf("After:  x=%s, y=%s\n", x, y)

	// Min/Max example
	numbers := []int{45, 23, 67, 12, 89, 34}
	min, max := getMinMax(numbers)
	fmt.Printf("Numbers: %v\n", numbers)
	fmt.Printf("Min: %d, Max: %d\n", min, max)

	// Named return values
	fmt.Println("\n=== Named Return Values ===")

	sum, product := calculate(5, 3)
	fmt.Printf("Sum: %d, Product: %d\n", sum, product)

	q, r := divide(17, 5)
	fmt.Printf("17 / 5 = %d remainder %d\n", q, r)

	// Ignoring return values
	fmt.Println("\n=== Ignoring Return Values ===")

	// Use only first value
	sumOnly, _ := calculate(10, 20)
	fmt.Println("Sum only:", sumOnly)

	// Use only second value
	_, productOnly := calculate(4, 5)
	fmt.Println("Product only:", productOnly)

	// Practical examples
	fmt.Println("\n=== Practical Examples ===")

	// Rectangle dimensions
	area, perimeter := rectangleProperties(5, 3)
	fmt.Printf("Rectangle 5x3 - Area: %d, Perimeter: %d\n", area, perimeter)

	// String operations
	length, upper := stringInfo("hello")
	fmt.Printf("String: 'hello' - Length: %d, Uppercase: %s\n", length, upper)

	// Circle calculations
	circ, area2 := circleProperties(7.0)
	fmt.Printf("Circle radius 7 - Circumference: %.2f, Area: %.2f\n", circ, area2)
}

// Rectangle area and perimeter
func rectangleProperties(length, width int) (area int, perimeter int) {
	area = length * width
	perimeter = 2 * (length + width)
	return
}

// String length and uppercase
func stringInfo(s string) (int, string) {
	length := len(s)
	upper := ""
	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			upper += string(char - 32)
		} else {
			upper += string(char)
		}
	}
	return length, upper
}

// Circle circumference and area
func circleProperties(radius float64) (circumference float64, area float64) {
	const pi = 3.14159
	circumference = 2 * pi * radius
	area = pi * radius * radius
	return
}
