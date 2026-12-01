package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

type Job struct {
	InputSize int
}

func estimateCost(job Job) int {
	const overhead = 4 + 8

	return overhead + job.InputSize
}

func parseJob(args []string) (Job, error) {
	if len(args) != 1 {
		return Job{}, fmt.Errorf("expected exactly one input size")
	}

	inputSize, err := strconv.Atoi(args[0])
	if err != nil {
		return Job{}, fmt.Errorf("invalid input size: %w", err)
	}

	if inputSize < 0 || inputSize > 1024 {
		return Job{}, fmt.Errorf("input must be between 0 and 1024")
	}

	return Job{InputSize: inputSize}, nil
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "worker" {
		if err := runWorker(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	job, err := parseJob(os.Args[1:])

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	cost := estimateCost(job)
	fmt.Println(cost)
}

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
