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
```

## Project layout

The root Go package contains the CLI entry point and its tests. Local builds go in `bin/`, which Git ignores.
