package main

import (
	"fmt"
	"os"
	"strconv"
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
