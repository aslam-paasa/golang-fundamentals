package main

import "fmt"

/**
 * Variadic Functions in Go
 * - A variadic function can accept multiple arguments.
 * - We use ... before the parameter type.
 * - Inside the function, variadic parameters behave like a slice.
 */

 /**
  * 1. Variadic Function
  *    - Accepts multiple integers as arguments.
  *    - Adds all numbers and returns the total.
  */
func sum(nums ...int) int {
	total := 0

	for _, num := range nums {
		total = total + num
	}

	return total
}

func main() {

	/**
	 * 2. Passing Multiple Arguments
	 *    - We can pass multiple values directly.
	 *    - Example: sum(3, 4, 5, 6)
	 */
	result := sum(3, 4, 5, 6)
	fmt.Println(result)

	/**
	 * 3. Passing a Slice to a Variadic Function
	 *    - A slice can be passed using ... after its name.
	 *    - ... spreads the slice values as individual arguments.
	 */
	nums := []int{3, 4, 5, 6}

	result = sum(nums...)
	fmt.Println(result)
}