//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"strings"
)

func main() {
	// String Basics
	fmt.Println("=== String Basics ===")

	var message string = "Hello, Go!"
	fmt.Println(message)

	// String literals
	greeting := "Hello"
	name := "World"

	// String concatenation
	fullGreeting := greeting + ", " + name + "!"
	fmt.Println(fullGreeting)

	// Multi-line strings using backticks
	multiLine := `This is a
multi-line
string in Go`
	fmt.Println(multiLine)

	// String length
	fmt.Println("\n=== String Length ===")
	text := "Hello"
	fmt.Printf("Length of '%s': %d\n", text, len(text))

	// Accessing characters (bytes)
	fmt.Println("\n=== Accessing Characters ===")
	word := "Hello"
	fmt.Printf("First character: %c (byte value: %d)\n", word[0], word[0])
	fmt.Printf("Second character: %c\n", word[1])

	// Strings package - Common operations
	fmt.Println("\n=== String Operations ===")

	str := "Hello, World!"

	// Contains
	fmt.Println("Contains 'World':", strings.Contains(str, "World"))

	// ToUpper / ToLower
	fmt.Println("Uppercase:", strings.ToUpper(str))
	fmt.Println("Lowercase:", strings.ToLower(str))

	// Replace
	newStr := strings.Replace(str, "World", "Go", 1)
	fmt.Println("Replaced:", newStr)

	// ReplaceAll
	repeated := "ha ha ha"
	fmt.Println("Replace all:", strings.ReplaceAll(repeated, "ha", "he"))

	// Split
	csv := "apple,banana,orange"
	fruits := strings.Split(csv, ",")
	fmt.Println("Split result:", fruits)

	// Join
	joined := strings.Join(fruits, " | ")
	fmt.Println("Joined:", joined)

	// Trim
	spaced := "  hello  "
	fmt.Printf("Original: '%s'\n", spaced)
	fmt.Printf("Trimmed: '%s'\n", strings.TrimSpace(spaced))

	// HasPrefix / HasSuffix
	filename := "document.pdf"
	fmt.Println("Starts with 'doc':", strings.HasPrefix(filename, "doc"))
	fmt.Println("Ends with '.pdf':", strings.HasSuffix(filename, ".pdf"))

	// Count
	sentence := "how much wood would a woodchuck chuck"
	fmt.Println("Count 'wood':", strings.Count(sentence, "wood"))

	// Index (find position)
	fmt.Println("Index of 'wood':", strings.Index(sentence, "wood"))

	// String formatting with fmt.Sprintf
	fmt.Println("\n=== String Formatting ===")

	personName := "Alice"
	age := 25
	formatted := fmt.Sprintf("%s is %d years old", personName, age)
	fmt.Println(formatted)

	// Runes (Unicode characters)
	fmt.Println("\n=== Runes (Unicode) ===")

	unicode := "Hello 世界"
	fmt.Println("String:", unicode)
	fmt.Println("Byte length:", len(unicode))
	fmt.Println("Rune length:", len([]rune(unicode)))

	// Iterating over runes
	for i, r := range unicode {
		fmt.Printf("Index %d: %c\n", i, r)
	}
}
