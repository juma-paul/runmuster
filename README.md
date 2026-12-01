# Runmuster

>Runmuster — A distributed job scheduler and execution platform in Go.

Runmuster will accept jobs over an API, store them durably in PostgreSQL, schedule them across workers with available capacity, and retry eligible work after failures.

## Current milestone

The CLI accepts an integer from 0 to 1024 and prints an estimated job cost of 12 plus the input size. Successful runs exit with status 0. Invalid input is reported on stderr and exits with status 2.

```sh
go test ./...
mkdir -p bin
go build -o bin/runmuster .
./bin/runmuster 100
./bin/runmuster worker
```

## Lesson 2 — Run and stop a worker process

Worker mode reads one input size per line and processes one job at a time. Each job simulates five seconds of work and prints its estimated cost to stdout. Startup and validation messages go to stderr. An invalid line is skipped. Press Ctrl-D on an empty line to end input and exit normally.

To request shutdown from another terminal, use `kill -TERM <pid>` with the PID printed at startup. The worker stops accepting work and gives an active job up to three seconds to finish before requesting cancellation. A clean shutdown exits with status 0 whether the job finished or was cancelled. Worker mode keeps no durable job state.

The child-process tests cover job input, output, normal exit on EOF, and SIGTERM while stdin remains open.

## Project layout

The root Go package contains the CLI, worker, and tests. Local builds go in `bin/`, which Git ignores.
