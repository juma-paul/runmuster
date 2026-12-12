package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func runWorker() error {
	shutdown, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()

	fmt.Fprintf(os.Stderr, "worker started: pid=%d\n", os.Getpid())

	lines := make(chan string)
	scanResult := make(chan error, 1)

	go func() {
		var scanErr error
		defer close(lines)
		defer func() {
			scanResult <- scanErr
		}()

		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-shutdown.Done():
				return
			}
		}
		scanErr = scanner.Err()
	}()

	for {
		select {
		case <-shutdown.Done():
			fmt.Fprintln(os.Stderr, "shutdown requested")
			return nil
		case line, ok := <-lines:
			if shutdown.Err() != nil {
				fmt.Fprintln(os.Stderr, "shutdown requested")
				return nil
			}

			if !ok {
				if err := <-scanResult; err != nil {
					return fmt.Errorf("read jobs from stdin: %w", err)
				}
				return nil
			}

			job, err := parseJob([]string{line})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}

			type jobResult struct {
				cost int
				err  error
			}

			result := make(chan jobResult, 1)
			jobCtx, cancelJob := context.WithCancel(context.Background())

			go func() {
				cost, err := processJob(jobCtx, job)
				result <- jobResult{cost: cost, err: err}
			}()

			var finished jobResult

			select {
			case finished = <-result:
			case <-shutdown.Done():
				fmt.Fprintln(os.Stderr, "shutdown requested; waiting for active job")

				select {
				case finished = <-result:
				case <-time.After(3 * time.Second):
					fmt.Fprintln(os.Stderr, "drain budget expired; cancelling active job")
					cancelJob()
					<-result
					return nil
				}
			}
			cancelJob()
			cost, err := finished.cost, finished.err

			if err != nil {
				return fmt.Errorf("process job: %w", err)
			}
			fmt.Println(cost)
		}
	}
}

func processJob(ctx context.Context, job Job) (int, error) {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	select {
	case <-timer.C:
		return estimateCost(job), nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
