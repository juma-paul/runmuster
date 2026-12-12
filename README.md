# Runmuster

Runmuster is a distributed execution platform under development in Go. The goal is to give applications one API to submit, monitor, and cancel jobs across a fleet of CPU and GPU workers.

**Today**, the CLI runs a local worker that simulates one job at a time. [Run it locally](#run-it-locally) to try graceful shutdown and cancellation.

## Target architecture

Applications decide what work needs to happen. Runmuster will persist job state in PostgreSQL, select a worker with the right capabilities and available capacity, and record each execution attempt. If a worker disappears, Runmuster will retry eligible jobs and prevent stale attempts from publishing results.

![Video, Software Factory, and AI applications submit jobs through the Runmuster API. Runmuster coordinates CPU and GPU workers running FFmpeg, AI inference, or a coding agent.](images/target-architecture.png)

Video processing and AI inference are the first planned workloads. Video encoding lets us measure how concurrent jobs compete for CPU and memory. Inference adds GPU placement and batching decisions. A Software Factory could later use the same API to run coding agents once workers can isolate untrusted code.

### Who owns what?

Consider a request to produce a 720p video. The design separates the decisions specific to video from the execution controls every workload needs.

| Component | Responsibility |
| --- | --- |
| Application | Request a 720p rendition and track the job by ID. |
| Runmuster | Select a worker, supervise the child process, enforce a deadline, and record the exit status. |
| Video handler | Validate the input, translate the preset into FFmpeg arguments, and verify the output. |
| FFmpeg | Decode, scale, and encode the video. |
| Operating system | Schedule threads, manage memory, and deliver signals. |

## Development path

The curriculum uses a distributed video processing product to develop and test the platform.

1. **Understand the machine.** Trace a Go executable from source to a running process and observe how it shuts down.
2. **Control execution.** Run FFmpeg under a Go worker, handle cancellation, and limit concurrent jobs.
3. **Coordinate workers.** Add an HTTP API, durable job claims, failure recovery, and scheduling across machines.
4. **Support more workloads.** Use media and inference experiments to identify shared execution controls, then extend isolation and resource limits for new applications.

**Next up** is *Run one real transcode safely*. The worker will supervise FFmpeg in place of its five-second timer. The key experiment is to interrupt a transcode and check what happens to the child process and its partial output.

## Run it locally

The CLI accepts an integer from 0 to 1024 and prints an estimated job cost of 12 plus the input size. Successful runs exit with status 0. Invalid input is reported on stderr and exits with status 2.

```sh
go test ./...
mkdir -p bin
go build -o bin/runmuster .
./bin/runmuster 100
./bin/runmuster worker
```

### Run and stop a worker process

Worker mode reads one input size per line and processes one job at a time. Each job simulates five seconds of work and prints its estimated cost to stdout. Startup and validation messages go to stderr. An invalid line is skipped. Press Ctrl-D on an empty line to end input and exit normally.

To request shutdown from another terminal, use `kill -TERM <pid>` with the PID printed at startup. The worker stops accepting work and gives an active job up to three seconds to finish before requesting cancellation. A clean shutdown exits with status 0 whether the job finished or was cancelled. Worker mode keeps no durable job state.

The child-process tests cover job input, output, normal exit on EOF, and SIGTERM while stdin remains open.

## Project layout

One Go package builds one executable. `main.go` handles CLI arguments and job cost estimation. `worker.go` runs jobs and manages shutdown. Tests live beside the code they exercise. Local builds go in `bin/`, which Git ignores.
