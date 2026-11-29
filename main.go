package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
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
	fmt.Fprintf(os.Stderr, "worker started: pid=%d\n", os.Getpid())

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		job, err := parseJob([]string{scanner.Text()})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		cost, err := processJob(context.Background(), job)
		if err != nil {
			return fmt.Errorf("process job: %w", err)
		}
		fmt.Println(cost)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read jobs from stdin: %w", err)
	}

	return nil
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
