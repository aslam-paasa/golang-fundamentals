package main

import "fmt"

/**
 * Enumerated Types in Go
 * - Enums represent a fixed set of values.
 * - Go uses custom types and constants to create enums.
 */

type OrderStatus string

/**
 * 1. Defining Order Status Constants
 *    - Each constant represents a valid order status.
 *    - All constants use the OrderStatus type.
 */
const (
	Received  OrderStatus = "received"
	Confirmed             = "confirmed"
	Prepared              = "prepared"
	Delivered             = "delivered"
)

/**
 * 2. Using Enum in a Function
 *    - The function accepts an OrderStatus value.
 *    - We pass a predefined status to the function.
 */
func changeOrderStatus(status OrderStatus) {
	fmt.Println("changing order status to", status)
}

func main() {

	/**
	 * 3. Passing an Enum Value
	 *    - Prepared is one of the defined order statuses.
	 *    - We pass it to changeOrderStatus().
	 */
	changeOrderStatus(Prepared)
}