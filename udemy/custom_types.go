package main

import "fmt"

// Define a new custom type named 'str' based on the built-in 'string' type.
// This is called a "type definition" — it creates a distinct type, not just an alias.
type str string

// Method Definition:
// This method 'display()' is defined with a receiver of type 'str'.
// It means this method can be called on any variable of type 'str'.
func (s str) display() {
	fmt.Println("The string is:", s)
}

// main() function — program entry point.
func main() {
	// Declare a variable of type 'str' and assign a string literal to it.
	var myStr str = "Hello, Go!"

	// Call the 'display()' method associated with 'str'.
	myStr.display()
}
