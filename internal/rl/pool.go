package rl

import "sync"

// WorkerPool runs up to workers concurrent jobs from a fan-out of integer IDs.
func WorkerPool(workers, jobCount int, fn func(id int)) {
	if workers < 1 {
		workers = 1
	}
	if workers > jobCount {
		workers = jobCount
	}
	jobs := make(chan int, jobCount)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				fn(id)
			}
		}()
	}
	for id := 0; id < jobCount; id++ {
		jobs <- id
	}
	close(jobs)
	wg.Wait()
}
