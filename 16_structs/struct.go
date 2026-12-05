package main

import (
	"fmt"
	"time"
)

/**
 * Structs in Go
 * - A struct is a custom data type that groups multiple fields together.
 * - Each field can have a different data type.
 * - Structs are used to represent real-world objects like customers and orders.
 */

/**
 * 1. Customer Struct
 *    - Defines a customer with name and phone fields.
 *    - Each field stores customer information.
 */
type customer struct {
	name  string
	phone string
}

/**
 * 2. Order Struct
 *    - Defines an order with multiple fields.
 *    - Each field can have a different data type.
 *    - createdAt stores the date and time of the order.
 */
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time

	/**
	 * 3. Struct Composition
	 *    - A struct can contain another struct as a field.
	 *    - Here, order contains customer.
	 *    - This allows us to reuse customer fields inside order.
	 */
	customer
}

/**
 * 4. Creating a Struct Using a Function
 *    - A function can create and return a struct.
 *    - We return a pointer to the order.
 */
// func newOrder(id string, amount float32, status string) *order {
// 	myOrder := order{
// 		id:     id,
// 		amount: amount,
// 		status: status,
// 	}
//
// 	return &myOrder
// }

/**
 * 5. Struct Receiver Method
 *    - A method is a function attached to a specific type.
 *    - The receiver allows the method to access struct fields.
 *    - A pointer receiver can modify the original struct.
 */
// func (o *order) changeStatus(status string) {
// 	o.status = status
// }

/**
 * 6. Reading Struct Values Using a Method
 *    - A method can return a value from the struct.
 *    - Here, getAmount returns the order amount.
 */
// func (o order) getAmount() float32 {
// 	return o.amount
// }

func main() {

	/**
	 * 7. Creating a Customer Struct
	 *    - We can create a struct using its field names.
	 *    - Each field gets the value assigned to it.
	 */
	// newCustomer := customer{
	// 	name:  "john",
	// 	phone: "1234567890",
	// }

	/**
	 * 8. Creating an Order Struct
	 *    - We create an order by assigning values to its fields.
	 *    - customer is another struct nested inside order.
	 */
	newOrder := order{
		id:     "1",
		amount: 30,
		status: "received",

		customer: customer{
			name:  "john",
			phone: "1234567890",
		},
	}

	/**
	 * 9. Accessing Nested Struct Fields
	 *    - We can access customer fields using newOrder.customer.
	 *    - We can also modify those fields directly.
	 */
	newOrder.customer.name = "robin"

	fmt.Println(newOrder)

	/**
	 * 10. Anonymous Struct
	 *     - A struct can be created without defining a named type.
	 *     - We define its fields directly where we need it.
	 */
	// language := struct {
	// 	name   string
	// 	isGood bool
	// }{"golang", true}
	//
	// fmt.Println(language)

	/**
	 * 11. Creating a Struct Using a Function
	 *     - We can call a function to create an order.
	 *     - The function returns a pointer to the order.
	 */
	// myOrder := newOrder("1", 30.50, "received")
	// fmt.Println(myOrder.amount)

	/**
	 * 12. Default Values (Zero Values)
	 *     - If we do not assign a value to a field, Go sets its default value.
	 *     - int     => 0
	 *     - float   => 0
	 *     - string  => ""
	 *     - bool    => false
	 */
	// myOrder := order{
	// 	id:     "1",
	// 	amount: 50.00,
	// 	status: "received",
	// }

	/**
	 * 13. Calling a Struct Method
	 *     - We can call methods using the struct variable.
	 *     - changeStatus modifies the order status.
	 */
	// myOrder.changeStatus("confirmed")
	// fmt.Println(myOrder)

	/**
	 * 14. Working with Time
	 *     - time.Now() returns the current date and time.
	 *     - We can store it inside the createdAt field.
	 */
	// myOrder.createdAt = time.Now()
	// fmt.Println(myOrder.status)

	/**
	 * 15. Creating Another Order
	 *     - We can create multiple struct values.
	 *     - Each order stores its own data.
	 */
	// myOrder2 := order{
	// 	id:        "2",
	// 	amount:    100,
	// 	status:    "delivered",
	// 	createdAt: time.Now(),
	// }

	/**
	 * 16. Updating Struct Fields
	 *     - We can directly modify struct fields.
	 *     - The updated value is stored in the struct.
	 */
	// myOrder.status = "paid"

	/**
	 * 17. Printing Struct Values
	 *     - fmt.Println() prints the struct and its field values.
	 */
	// fmt.Println("Order struct", myOrder2)
	// fmt.Println("Order struct", myOrder)
}
