package main

import "fmt"

func main() {

	/**
	 * Functions in Go
	 * - Functions are reusable blocks of code.
	 * - A function can accept parameters and return values.
	 */

	/**
	 * 1. Basic Function
	 *    - Takes two integers as parameters.
	 *    - Returns their sum.
	 */
	add := func(a, b int) int {
		return a + b
	}

	result := add(3, 5)
	fmt.Println(result)

	/**
	 * 2. Multiple Return Values
	 *    - A function can return multiple values.
	 *    - The values are received in the same order in which they are returned.
	 */
	getLanguages := func() (string, string, bool) {
		return "golang", "javascript", true
	}

	lang1, lang2, _ := getLanguages()
	fmt.Println(lang1, lang2)

	/**
	 * 3. Function as a Parameter
	 *    - A function can be passed as an argument to another function.
	 *    - Functions can be treated like values.
	 */
	process := func(fn func(a int) int) {
		fn(1)
	}

	fn := func(a int) int {
		return 2
	}

	process(fn)

	/**
	 * 4. Function Returning a Function
	 *    - A function can return another function.
	 *    - The returned function can then be stored in a variable and called.
	 */
	processIt := func() func(a int) int {
		return func(a int) int {
			return 4
		}
	}

	fn2 := processIt()
	fmt.Println(fn2(6))
}