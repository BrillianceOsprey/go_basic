//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"math"
)

func main() {
	// Integer Types
	fmt.Println("=== Integer Types ===")

	// Signed integers
	var a int = 42      // Platform dependent (32 or 64 bit)
	var b int8 = 127    // -128 to 127
	var c int16 = 32767 // -32768 to 32767
	var d int32 = 2147483647
	var e int64 = 9223372036854775807

	fmt.Println("int:", a)
	fmt.Println("int8:", b)
	fmt.Println("int16:", c)
	fmt.Println("int32:", d)
	fmt.Println("int64:", e)

	// Unsigned integers (only positive)
	var u1 uint = 42
	var u2 uint8 = 255 // 0 to 255 (also called byte)
	var u3 uint16 = 65535
	var u4 uint32 = 4294967295

	fmt.Println("\nuint:", u1)
	fmt.Println("uint8:", u2)
	fmt.Println("uint16:", u3)
	fmt.Println("uint32:", u4)

	// Floating-Point Types
	fmt.Println("\n=== Floating-Point Types ===")

	var f1 float32 = 3.14
	var f2 float64 = 3.141592653589793

	fmt.Println("float32:", f1)
	fmt.Println("float64:", f2)
	fmt.Printf("float64 (6 decimals): %.6f\n", f2)

	// Arithmetic Operations
	fmt.Println("\n=== Arithmetic Operations ===")

	x, y := 10, 3

	fmt.Printf("%d + %d = %d\n", x, y, x+y)  // Addition
	fmt.Printf("%d - %d = %d\n", x, y, x-y)  // Subtraction
	fmt.Printf("%d * %d = %d\n", x, y, x*y)  // Multiplication
	fmt.Printf("%d / %d = %d\n", x, y, x/y)  // Division (integer)
	fmt.Printf("%d %% %d = %d\n", x, y, x%y) // Modulus (remainder)

	// Floating-point division
	var p, q float64 = 10, 3
	fmt.Printf("%.2f / %.2f = %.2f\n", p, q, p/q)

	// Increment and Decrement
	fmt.Println("\n=== Increment/Decrement ===")
	counter := 5
	fmt.Println("counter:", counter)
	counter++ // counter = counter + 1
	fmt.Println("After counter++:", counter)
	counter-- // counter = counter - 1
	fmt.Println("After counter--:", counter)

	// Math package functions
	fmt.Println("\n=== Math Functions ===")

	fmt.Println("sqrt(16):", math.Sqrt(16))
	fmt.Println("pow(2, 3):", math.Pow(2, 3))
	fmt.Println("abs(-5):", math.Abs(-5))
	fmt.Println("max(10, 20):", math.Max(10, 20))
	fmt.Println("min(10, 20):", math.Min(10, 20))
	fmt.Println("ceil(3.2):", math.Ceil(3.2))
	fmt.Println("floor(3.8):", math.Floor(3.8))
	fmt.Println("round(3.6):", math.Round(3.6))

	// Type Conversion
	fmt.Println("\n=== Type Conversion ===")

	var intNum int = 42
	var floatNum float64 = float64(intNum) // int to float64
	fmt.Printf("int %d converted to float64: %.2f\n", intNum, floatNum)

	var pi float64 = 3.14
	var truncated int = int(pi) // float64 to int (truncates decimal)
	fmt.Printf("float64 %.2f converted to int: %d\n", pi, truncated)
}
