package main

import (
	"fmt"
	"sync"
)

/**
 * Goroutines and WaitGroup
 * - Goroutines run functions concurrently.
 * - WaitGroup waits for all goroutines to finish.
 */

/**
 * 1. Task Function
 *    - id stores the task number.
 *    - w receives the WaitGroup pointer.
 *    - Done() tells WaitGroup that the task is finished.
 */
func task(id int, w *sync.WaitGroup) {

	/**
	 * 2. defer
	 *    - defer delays a statement until the function finishes.
	 *    - Done() decreases the WaitGroup counter by 1.
	 *    - It runs automatically when task() finishes.
	 */
	defer w.Done()

	fmt.Println("doing task", id)
}

func main() {

	/**
	 * 3. Creating WaitGroup
	 *    - wg tracks how many tasks are left to finish.
	 *    - Its counter starts at 0.
	 */
	var wg sync.WaitGroup

	/**
	 * 4. Starting Tasks
	 *    - Loop runs 11 times (0 to 10).
	 *    - Add(1) increases the counter for each task.
	 *    - go starts task() concurrently.
	 *    - &wg passes the memory address of WaitGroup.
	 */
	for i := 0; i <= 10; i++ {
		wg.Add(1)
		go task(i, &wg)
	}

	/**
	 * 5. Waiting for Tasks
	 *    - Wait() stops main from continuing.
	 *    - It waits until the counter becomes 0.
	 *    - Each task calls Done() when it finishes.
	 */
	wg.Wait()
}