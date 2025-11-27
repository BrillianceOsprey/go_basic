//go:build ignore
// +build ignore

package main

import "fmt"

// This is a single-line comment
// Comments are ignored by the compiler
// Use them to explain your code

/*
This is a multi-line comment
You can write multiple lines
Useful for longer explanations
*/

/*
Package-level documentation
This comment would describe the package if it were above "package main"
*/

// main is the entry point of the program
func main() {
	// Print a welcome message
	fmt.Println("Learning about comments in Go")

	// Variables to demonstrate commenting
	var x int = 10 // This is an inline comment
	var y int = 20 // Another inline comment

	/* You can also use multi-line comment style inline */
	result := x + y

	fmt.Printf("Sum: %d\n", result)

	/*
		Multi-line comments are great for:
		- Temporarily disabling code
		- Longer explanations
		- Documentation blocks
	*/

	// TODO: Add more examples later
	// FIXME: This needs improvement
	// NOTE: Remember to test this

	fmt.Println("Program complete!")
}

// Note: Go also supports documentation comments
// These are special comments that start with the name being documented
// They're used to generate documentation with `go doc`
