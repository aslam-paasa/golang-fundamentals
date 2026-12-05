package main

import (
	"fmt"
	"time"
)

/**
 * Channels in Go
 * - Channels allow goroutines to send and receive data.
 * - They help goroutines communicate with each other.
 * - Sending and receiving data usually makes goroutines wait until the other side is ready.
 */

/**
 * 1. Receiving Data from a Channel
 *    - numChan receives integer values.
 *    - range reads values from the channel one by one.
 *    - The loop continues until the channel is closed.
 */
// func processNum(numChan chan int) {
// 	for num := range numChan {
// 		fmt.Println("processing number", num)
// 		time.Sleep(time.Second)
// 	}
// }

/**
 * 2. Sending Data to a Channel
 *    - result is a channel used to send the sum.
 *    - The function adds two numbers.
 *    - It sends the result through the channel.
 */
// func sum(result chan int, num1 int, num2 int) {
// 	numResult := num1 + num2
// 	result <- numResult
// }

/**
 * 3. Using a Channel to Signal Completion
 *    - done tells the main function that the task is finished.
 *    - defer sends true when the function finishes.
 */
// func task(done chan bool) {
// 	defer func() { done <- true }()
//
// 	fmt.Println("processing...")
// }

/**
 * 4. Sending and Receiving Email Tasks
 *    - emailChan receives email addresses.
 *    - done sends a signal when all emails are processed.
 */
func emailSender(emailChan <-chan string, done chan<- bool) {

	/**
	 * 5. defer
	 *    - Runs the statement when the function finishes.
	 *    - Sends true to done to tell main that the work is finished.
	 */
	defer func() { done <- true }()

	/**
	 * 6. Reading Emails from a Channel
	 *    - range receives emails one by one.
	 *    - The loop continues until emailChan is closed.
	 */
	for email := range emailChan {
		fmt.Println("sending email to", email)

		/**
		 * time.Sleep()
		 * - Pauses the current goroutine for the given time.
		 * - Here, it waits for 1 second before processing the next email.
		 */
		time.Sleep(time.Second)
	}
}

func main() {

	/**
	 * 7. Creating Channels
	 *    - chan1 carries integer values.
	 *    - chan2 carries string values.
	 *    - make() creates the channels.
	 */
	chan1 := make(chan int)
	chan2 := make(chan string)

	/**
	 * 8. Sending Data to Channels
	 *    - go starts a separate goroutine.
	 *    - <- sends data into a channel.
	 *    - The sender waits until another goroutine receives the data.
	 */
	go func() {
		chan1 <- 10
	}()

	go func() {
		chan2 <- "pong"
	}()

	/**
	 * 9. select
	 *    - select waits for a channel operation to become ready.
	 *    - It receives data from whichever channel is ready first.
	 *    - If both are ready, it chooses one randomly.
	 */
	for i := 0; i < 2; i++ {
		select {

		/**
		 * 10. Receiving from chan1
		 *     - <-chan1 receives the value from chan1.
		 *     - The received value is stored in chan1Val.
		 */
		case chan1Val := <-chan1:
			fmt.Println("received data from chan1", chan1Val)

		/**
		 * 11. Receiving from chan2
		 *     - <-chan2 receives the value from chan2.
		 *     - The received value is stored in chan2Val.
		 */
		case chan2Val := <-chan2:
			fmt.Println("received data from chan2", chan2Val)
		}
	}

	/**
	 * 12. Buffered Channel
	 *     - Buffer allows a channel to hold values without immediate receiving.
	 *     - Here, the channel can hold up to 100 email addresses.
	 */
	// emailChan := make(chan string, 100)

	/**
	 * 13. Completion Channel
	 *     - done carries a signal when the task is finished.
	 */
	// done := make(chan bool)

	/**
	 * 14. Starting Email Sender
	 *     - go runs emailSender in a separate goroutine.
	 *     - It waits for emails to arrive in emailChan.
	 */
	// go emailSender(emailChan, done)

	/**
	 * 15. Sending Emails
	 *     - Loop sends 5 email addresses into the channel.
	 *     - fmt.Sprintf() creates a string using the loop value.
	 */
	// for i := 0; i < 5; i++ {
	// 	emailChan <- fmt.Sprintf("%d@gmail.com", i)
	// }

	// fmt.Println("done sending.")

	/**
	 * 16. Closing a Channel
	 *     - close() tells the receiver that no more values will be sent.
	 *     - range can stop when it finds the channel is closed and empty.
	 */
	// close(emailChan)

	/**
	 * 17. Waiting for Completion
	 *     - <-done receives the completion signal.
	 *     - Main waits until emailSender finishes its work.
	 */
	// <-done

	/**
	 * 18. Sending and Receiving Channel Values
	 *     - <- sends a value into a channel.
	 *     - Receiving from a channel reads the sent value.
	 */
	// emailChan <- "1@example.com"
	// emailChan <- "2@example.com"

	// fmt.Println(<-emailChan)
	// fmt.Println(<-emailChan)

	/**
	 * 19. Blocking Until a Task Finishes
	 *     - done is used to receive a completion signal.
	 *     - Main waits until task sends true.
	 */
	// done := make(chan bool)
	// go task(done)

	// <-done

	/**
	 * 20. Receiving a Function Result
	 *     - result channel receives the sum from sum().
	 *     - Main waits until the result is received.
	 */
	// result := make(chan int)
	// go sum(result, 4, 5)

	// res := <-result
	// fmt.Println(res)

	/**
	 * 21. Sending Random Numbers
	 *     - numChan carries integer values.
	 *     - processNum receives and processes the numbers.
	 *     - The loop keeps sending random numbers.
	 */
	// numChan := make(chan int)
	// go processNum(numChan)

	// for {
	// 	numChan <- rand.Intn(100)
	// }

	/**
	 * 22. Sending and Receiving Messages
	 *     - messageChan carries string messages.
	 *     - The sender sends "ping".
	 *     - The receiver reads the message.
	 *     - Both operations wait until the other side is ready.
	 */
	// messageChan := make(chan string)

	// messageChan <- "ping"

	// msg := <-messageChan

	// fmt.Println(msg)
}