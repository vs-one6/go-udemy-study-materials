package main

import "fmt"

func main() {
	// Create a slice of integers with initial values
	numbers := []int{10, 20, 30, 40, 50}
	fmt.Println("Original slice:", numbers)

	// Slicing: get elements from index 1 to 3 (excluding 3)
	subSlice := numbers[1:3]
	fmt.Println("Sub-slice (numbers[1:3]):", subSlice)

	// Append elements to a slice
	numbers = append(numbers, 60, 70)
	fmt.Println("After appending:", numbers)

	// Create a slice with make (length 3, capacity 5)
	s := make([]int, 3, 5)
	fmt.Println("Slice created with make:", s)
	fmt.Printf("Length: %d, Capacity: %d\n", len(s), cap(s))

	// Modify an element in the slice
	numbers[0] = 100
	fmt.Println("After modifying first element:", numbers)

	// Iterate over a slice
	fmt.Println("Iterating over slice:")
	for i, v := range numbers {
		fmt.Printf("Index %d: Value %d\n", i, v)
	}
}
// Note: Slices in Go are dynamic and can grow as needed, unlike arrays which have a fixed size.
// Slices are built on top of arrays and provide a more flexible way to work with collections of data.
// They consist of a pointer to an underlying array, a length, and a capacity.
// Slices can be created using literals, the make function, or by slicing existing arrays or slices.
// Slices are reference types, meaning that when you pass a slice to a function, you are passing a reference to the underlying array.
// Modifying a slice inside a function will affect the original slice.
// Be cautious when appending to slices, as it may lead to reallocation of the underlying array if the capacity is exceeded.
// When a slice is reallocated, it may no longer share the same underlying array as the original slice.
//	This behavior is important to understand when working with slices in Go.
//   They are memory efficient and provide powerful capabilities for handling collections of data.
//append function creates a new slice if the existing slice does not have enough capacity to accommodate the new elements being added.
// Example: Appending elements to a slice
fruits := []string{"apple", "banana"}
fmt.Println("Original fruits slice:", fruits)

// Append a single element
fruits = append(fruits, "cherry")
fmt.Println("After appending one fruit:", fruits)

// Append multiple elements
fruits = append(fruits, "date", "elderberry")
fmt.Println("After appending multiple fruits:", fruits)
// Example: Append all elements from another slice using the three-dot operator
moreNumbers := []int{80, 90, 100}
numbers = append(numbers, moreNumbers...)
fmt.Println("After appending moreNumbers slice:", numbers)