package services

import (
	"sync"
)

type Result [T any]struct {
    Value T
    Err error
}

func ProcessConcurrently[T any, P any](
	workers int,
	jobs []P,
	pfunc func(P) (T, error),
	results chan<- Result[T],
) {
	var wg sync.WaitGroup
	jobChan := make(chan P, len(jobs))

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for job := range jobChan {
                result, err := pfunc(job)
                results <- Result[T] {Value: result, Err: err}
			}
		}()
	}

	go func() {
		for _, job := range jobs {
			jobChan <- job
		}

		close(jobChan)
	}()

	wg.Wait()
	close(results)
}
