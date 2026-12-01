package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestWorkerProcess(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "runmuster")

	build := exec.Command("go", "build", "-o", binary, ".")
	output, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("build worker: %v\n%s", err, output)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	worker := exec.CommandContext(ctx, binary, "worker")
	worker.Stdin = strings.NewReader("100\n")

	var stderr bytes.Buffer
	worker.Stderr = &stderr

	stdout, err := worker.Output()
	if err != nil {
		t.Fatalf("run worker: %v", err)
	}

	if got := string(stdout); got != "112\n" {
		t.Fatalf("stdout = %q, want %q", got, "112\n")
	}

	if got := stderr.String(); !strings.Contains(got, "worker started: pid=") {
		t.Fatalf("stderr = %q, want a worker startup message", got)
	}

	t.Run("SIGTERM while idle", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		child := exec.CommandContext(ctx, binary, "worker")

		stdin, err := child.StdinPipe()
		if err != nil {
			t.Fatalf("open worker stdin: %v", err)
		}
		defer stdin.Close()

		stderr, err := child.StderrPipe()
		if err != nil {
			t.Fatalf("open worker stderr: %v", err)
		}

		if err := child.Start(); err != nil {
			t.Fatalf("start worker: %v", err)
		}
		t.Cleanup(func() {
			if child.ProcessState == nil {
				_ = child.Process.Kill()
				_ = child.Wait()
			}
		})

		logs := bufio.NewReader(stderr)
		startup, err := logs.ReadString('\n')
		if err != nil {
			t.Fatalf("read worker startup message: %v", err)
		}
		if !strings.HasPrefix(startup, "worker started: pid=") {
			t.Fatalf("unexpected startup message: %q", startup)
		}

		if err := child.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatalf("signal worker: %v", err)
		}

		remaining, err := io.ReadAll(logs)
		if err != nil {
			t.Fatalf("read remaining worker stderr: %v", err)
		}

		if err := child.Wait(); err != nil {
			t.Fatalf("wait for worker: %v", err)
		}

		if !strings.Contains(string(remaining), "shutdown requested\n") {
			t.Fatalf("worker stderr = %q, want shutdown message", remaining)
		}
	})

}
