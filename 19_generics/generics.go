package main

import "fmt"

/**
 * Generics in Go
 * - Generics allow us to use the same function with different data types.
 * - We don't need to write separate functions for int, string, bool, etc.
 */

/**
 * 1. Generic Function
 *    - T represents the type of items in the slice.
 *    - V represents the type of name.
 *    - T and V can be different data types.
 *    - The function prints each item along with the name.
 */
func printSlice[T comparable, V string](items []T, name V) {
	for _, item := range items {
		fmt.Println(item, name)
	}
}

// Normal function that works only with string slices
// func printStringSlice(items []string) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

/**
 * 2. Generic Struct (Stack)
 *    - A stack follows LIFO (Last In, First Out).
 *    - T allows the stack to store different data types.
 *    - We can create a stack of strings, integers, etc.
 */
// type stack[T any] struct {
// 	elements []T
// }

func main() {

	/**
	 * 3. Creating a Generic Struct
	 *    - stack[string] creates a stack that stores strings.
	 */
	// myStack := stack[string]{
	// 	elements: []string{"golang"},
	// }

	// fmt.Println(myStack)

	/**
	 * 4. Creating Slices
	 *    - We can create slices of different data types.
	 */
	// nums := []int{1, 2, 3}
	// names := []string{"golang", "typescript"}

	vals := []bool{true, false, true}

	/**
	 * 5. Calling a Generic Function
	 *    - printSlice accepts the slice and a name.
	 *    - T becomes bool because vals contains bool values.
	 *    - V becomes string because "john" is a string.
	 *    - The function prints each value along with the name.
	 */
	// printStringSlice(names)

	printSlice(vals, "john")
}
