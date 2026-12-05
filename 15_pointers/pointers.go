package main

import "fmt"

/**
 * Pointers in Go
 * - A pointer stores the memory address of a variable.
 * - We use & to get the memory address of a variable.
 * - We use * to access or modify the value stored at an address.
 */

/**
 * 1. Passing a Value (Pass by Value)
 *    - A copy of the variable is passed to the function.
 *    - Changes inside the function do not affect the original variable.
 */
 
// func changeNum(num int) {
// 	num = 5
// 	fmt.Println("In changeNum", num)
// }

/**
 * 2. Passing a Pointer
 *    - A pointer stores the memory address of a variable.
 *    - We use *int to accept a pointer to an integer.
 *    - Changes made using the pointer affect the original variable.
 */
func changeNum(num *int) {

	/**
	 * 3. Dereferencing a Pointer
	 *    - *num accesses the value stored at the memory address.
	 *    - We can modify the original variable using *num.
	 */
	*num = 5

	fmt.Println("In changeNum", *num)
}

func main() {

	/**
	 * 4. Creating a Variable
	 *    - num stores the integer value 1.
	 */
	num := 1

	/**
	 * 5. Passing a Variable by Value
	 *    - Passing num sends a copy of its value.
	 *    - The original variable remains unchanged.
	 */
	// changeNum(num)

	/**
	 * 6. Passing a Memory Address
	 *    - &num gives the memory address of num.
	 *    - Passing the address allows the function to modify num.
	 */
	changeNum(&num)

	/**
	 * 7. Printing a Memory Address
	 *    - &num returns the memory address of the variable.
	 */
	// fmt.Println("Memory address", &num)

	/**
	 * 8. Checking the Original Value
	 *    - The original num is now 5.
	 *    - The function modified it through the pointer.
	 */
	fmt.Println("After changeNum in main", num)
}