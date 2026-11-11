package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

type Job struct {
	ID    int
	Value int
}

type Result struct {
	JobID    int
	Output   int
	WorkerID int
	Error    error
}

func fetchData(ctx context.Context, job Job) (int, error) {
	delay := time.Duration(rand.Intn(100)) * time.Millisecond
	select {
	case <-time.After(delay):
		if rand.Intn(10) == 0 {
			return 0, fmt.Errorf("job %d failed: transient error", job.ID)
		}
		return job.Value * 2, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func rateLimiter(ctx context.Context, n int) <-chan struct{} {
	tokens := make(chan struct{}, n)
	go func() {
		defer close(tokens)
		ticker := time.NewTicker(time.Second / time.Duration(n))
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				select {
				case tokens <- struct{}{}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return tokens
}

func worker(
	ctx context.Context,
	id int,
	jobs <-chan Job,
	results chan<- Result,
	limiter <-chan struct{},
	wg *sync.WaitGroup,
	processed *atomic.Int64,
) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			select {
			case <-limiter:
			case <-ctx.Done():
				return
			}

			output, err := fetchData(ctx, job)
			processed.Add(1)

			select {
			case results <- Result{JobID: job.ID, Output: output, WorkerID: id, Error: err}:
			case <-ctx.Done():
				fmt.Printf("A job %d has failed by worker %d with error %v\n", id, job.ID, err)
				return
			}
		}
	}
}

func retryWithBackoff(ctx context.Context, job Job, maxRetries int) Result {
	var lastErr error
	backoff := 50 * time.Millisecond
	for attempt := 0; attempt <= maxRetries; attempt++ {
		output, err := fetchData(ctx, job)
		if err == nil {
			return Result{JobID: job.ID, Output: output, WorkerID: -1}
		}
		lastErr = err
		select {
		case <-time.After(backoff):
			backoff *= 2 // exponential backoff
		case <-ctx.Done():
			return Result{JobID: job.ID, Error: ctx.Err()}
		}
	}
	return Result{JobID: job.ID, Error: fmt.Errorf("max retries exceeded: %w", lastErr)}
}

func main() {
	rand.New(rand.NewSource(time.Now().UnixNano()))

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	const (
		numJobs    = 50
		numWorkers = 5
		rateLimit  = 10
	)

	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)
	limiter := rateLimiter(ctx, rateLimit)

	var wg sync.WaitGroup
	var processed atomic.Int64

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, limiter, &wg, &processed)
	}

	go func() {
		defer close(jobs)
		for i := 1; i <= numJobs; i++ {
			select {
			case jobs <- Job{ID: i, Value: i * 10}:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	retryWg := &sync.WaitGroup{}
	var success, failed, retried atomic.Int64

	for result := range results {
		if result.Error != nil {
			fmt.Printf("❌ Job %2d failed on worker %d: %v\n",
				result.JobID, result.WorkerID, result.Error)

			// Retry in a separate goroutine
			retryWg.Add(1)
			go func(r Result) {
				defer retryWg.Done()
				retried.Add(1)
				retryResult := retryWithBackoff(ctx, Job{ID: r.JobID, Value: r.JobID * 10}, 3)
				if retryResult.Error != nil {
					failed.Add(1)
					fmt.Printf("💀 Job %2d permanently failed: %v\n",
						r.JobID, retryResult.Error)
				} else {
					success.Add(1)
					fmt.Printf("✅ Job %2d succeeded after retry: %d\n",
						r.JobID, retryResult.Output)
				}
			}(result)
		} else {
			success.Add(1)
			fmt.Printf("✅ Job %2d ok (worker %d): %d\n",
				result.JobID, result.WorkerID, result.Output)
		}
	}

	retryWg.Wait()

	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Total processed: %d\n", processed.Load())
	fmt.Printf("Success:         %d\n", success.Load())
	fmt.Printf("Retried:         %d\n", retried.Load())
	fmt.Printf("Failed:          %d\n", failed.Load())
}
