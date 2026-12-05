package main

import "fmt"

/**
 * Closures in Go
 * - A closure is a function that remembers variables from its outer function.
 * - It can access and modify those variables even after the outer function ends.
 */

/**
 * 1. Function Returning a Closure
 *    - counter() returns another function.
 *    - count is a local variable of counter().
 *    - The returned function can still access and modify count.
 */
func counter() func() int {
	var count int = 0

	return func() int {

		/**
		 * 2. Accessing Outer Function Variables
		 *    - count belongs to the outer function.
		 *    - The inner function increases count by 1.
		 *    - It returns the updated count.
		 */
		count += 1
		return count
	}
}

func main() {

	/**
	 * 3. Creating a Closure
	 *    - counter() returns a function.
	 *    - increment stores that returned function.
	 *    - The function remembers the count variable.
	 */
	increment := counter()

	/**
	 * 4. Calling a Closure
	 *    - Each call increases the same count variable.
	 *    - The previous value is remembered between calls.
	 */
	fmt.Println(increment()) // 1
	fmt.Println(increment()) // 2
}