package main

import (
	"fmt"
	"sync"
)

/**
 * Mutex and WaitGroup in Go
 * - Mutex prevents multiple goroutines from modifying shared data at the same time.
 * - WaitGroup allows the main goroutine to wait until all goroutines finish.
 * - Together, they help manage concurrent execution and protect shared data.
 */

/**
 * 1. Struct with Mutex
 *    - post stores the number of views.
 *    - views is shared data that multiple goroutines will update.
 *    - sync.Mutex is used to protect views from concurrent modifications.
 *    - Only one goroutine can hold the mutex lock at a time.
 */
type post struct {
	views int
	mu    sync.Mutex
}

/**
 * 2. Pointer Receiver and WaitGroup
 *    - (p *post) is a pointer receiver.
 *    - It allows inc() to modify the original post struct.
 *    - wg *sync.WaitGroup receives the address of a WaitGroup.
 *    - The same WaitGroup is shared between main and all goroutines.
 *
 * 3. defer
 *    - defer executes the function when inc() finishes.
 *    - p.mu.Unlock() releases the mutex lock.
 *    - wg.Done() decreases the WaitGroup counter by 1.
 *    - These operations run even when inc() returns normally.
 */
func (p *post) inc(wg *sync.WaitGroup) {
	defer func() {
		p.mu.Unlock()
		wg.Done()
	}()

	/**
	 * 4. Mutex Lock
	 *    - Lock() allows only one goroutine to access the protected data.
	 *    - If another goroutine already holds the lock, this goroutine waits.
	 *    - Once the lock is acquired, views can be safely updated.
	 */
	p.mu.Lock()

	/**
	 * 5. Updating Shared Data
	 *    - Increases the post views by 1.
	 *    - Mutex ensures that concurrent goroutines do not update views
	 *      at the same time.
	 */
	p.views += 1
}

/**
 * 6. Creating a WaitGroup
 *    - sync.WaitGroup tracks the completion of goroutines.
 *    - wg.Add(1) increases the counter before starting a goroutine.
 *    - wg.Done() decreases the counter when a goroutine finishes.
 *    - wg.Wait() blocks main until the counter becomes zero.
 */
func main() {
	var wg sync.WaitGroup

	/**
	 * 7. Creating a Post
	 *    - myPost is an instance of the post struct.
	 *    - views is initialized to 0.
	 *    - All 100 goroutines will update this same post instance.
	 */
	myPost := post{views: 0}

	/**
	 * 8. Starting Multiple Goroutines
	 *    - The loop runs 100 times.
	 *    - wg.Add(1) registers one task in the WaitGroup.
	 *    - go starts inc() in a separate goroutine.
	 *    - &wg passes the memory address of the WaitGroup.
	 *    - All goroutines work on the same myPost instance.
	 */
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go myPost.inc(&wg)

	}

	/**
	 * 9. Waiting for Goroutines
	 *    - wg.Wait() blocks the main goroutine.
	 *    - Main continues only after all 100 goroutines finish.
	 *    - Each goroutine calls wg.Done() through defer.
	 */
	wg.Wait()

	/**
	 * 10. Printing the Final Result
	 *     - fmt.Println() prints the final number of views.
	 *     - Each goroutine increments views exactly once.
	 *     - Expected output is 100.
	 */
	fmt.Println(myPost.views)
}