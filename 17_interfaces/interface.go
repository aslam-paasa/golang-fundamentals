package main

import "fmt"

/**
 * Interfaces in Go
 * - An interface defines a set of methods that a type must implement.
 * - It tells us what a type can do, not how it does it.
 * - Interfaces help us write flexible and reusable code.
 */

/**
 * 1. Creating an Interface
 *    - paymenter defines the methods required for a payment gateway.
 *    - Any type implementing these methods satisfies the interface.
 *    - Different payment gateways can implement the same interface.
 */
type paymenter interface {
	pay(amount float32)
	refund(amount float32, account string)
}

/**
 * 2. Struct Using an Interface
 *    - payment struct stores a payment gateway.
 *    - gateway can hold any type that implements paymenter.
 *    - This allows us to use different payment gateways without changing payment.
 */
type payment struct {
	gateway paymenter
}

/**
 * 3. Open-Closed Principle (OCP)
 *    - A type should be open for extension but closed for modification.
 *    - We can add new payment gateways without changing makePayment().
 *    - The payment logic depends on an interface instead of a specific gateway.
 */
func (p payment) makePayment(amount float32) {

	/**
	 * 4. Using an Interface
	 *    - We call pay() through the gateway interface.
	 *    - The actual implementation depends on the gateway passed to payment.
	 *    - This allows different gateways to work with the same payment logic.
	 */

	// razorpayPaymentGw := razorpay{}
	// stripePaymentGw := stripe{}
	// razorpayPaymentGw.pay(amount)

	p.gateway.pay(amount)
}

/**
 * 5. Razorpay Payment Gateway
 *    - razorpay is a struct that implements the paymenter interface.
 *    - It provides its own implementation of the pay() method.
 */
type razorpay struct{}

func (r razorpay) pay(amount float32) {
	// Logic to make payment
	fmt.Println("making payment using razorpay", amount)
}

/**
 * 6. Stripe Payment Gateway
 *    - stripe can also implement the paymenter interface.
 *    - It provides its own payment logic.
 *    - We can use it without modifying the payment struct.
 */
// type stripe struct{}
//
// func (s stripe) pay(amount float32) {
// 	fmt.Println("making payment using stripe", amount)
// }

/**
 * 7. Fake Payment Gateway
 *    - fakepayment is used for testing purposes.
 *    - It implements the pay() method without making a real payment.
 *    - This allows us to test payment logic safely.
 */
type fakepayment struct{}

func (f fakepayment) pay(amount float32) {
	fmt.Println("making payment using fake gateway for testing purpose")
}

/**
 * 8. Adding a New Payment Gateway
 *    - paypal is another payment gateway.
 *    - It implements the pay() method required by the interface.
 *    - We can add it without changing existing payment logic.
 */
type paypal struct{}

func (p paypal) pay(amount float32) {
	fmt.Println("making payment using paypal", amount)
}

/**
 * 9. Implementing the Refund Method
 *    - paypal also provides a refund() method.
 *    - This method is required to fully implement paymenter.
 *    - amount represents the refund amount.
 *    - account represents the account receiving the refund.
 */
func (p paypal) refund(amount float32, account string) {

}

func main() {

	/**
	 * 10. Creating a Payment Gateway
	 *     - We create an instance of the paypal gateway.
	 *     - This gateway will be used to process payments.
	 */
	// stripePaymentGw := stripe{}
	// razorpayPaymentGw := razorpay{}

	// fakeGw := fakepayment{}

	paypalGw := paypal{}

	/**
	 * 11. Passing a Gateway to the Payment Struct
	 *     - We assign paypalGw to the gateway interface.
	 *     - The payment struct can now use paypal for payments.
	 *     - We can replace paypal with another gateway without changing makePayment().
	 */
	newPayment := payment{
		gateway: paypalGw,
	}

	/**
	 * 12. Making a Payment
	 *     - makePayment() calls the pay() method of the assigned gateway.
	 *     - Here, paypal handles the payment.
	 */
	newPayment.makePayment(100)
}
