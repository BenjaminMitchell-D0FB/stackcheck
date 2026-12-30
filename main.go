package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

const usage = "Usage: stackcheck scan\nInspect running Docker containers using a local Unix socket.\n"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") || len(args) == 2 && args[0] == "scan" && args[1] == "--help" {
		fmt.Fprint(out, usage)
		return 0
	}
	if len(args) != 1 || args[0] != "scan" {
		fmt.Fprint(errOut, usage)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	containers, err := readContainers(ctx)
	if err != nil {
		fmt.Fprintln(errOut, "stackcheck:", err)
		return 2
	}
	result := audit(containers)
	if err := writeReport(out, len(containers), result); err != nil {
		fmt.Fprintln(errOut, "stackcheck: cannot write report")
		return 2
	}
	if len(result.findings) > 0 && result.findings[0].level >= high {
		return 1
	}
	return 0
}

func writeReport(out io.Writer, count int, r report) error {
	if count == 0 {
		_, err := fmt.Fprintln(out, "No running containers. No score calculated.")
		return err
	}
	if _, err := fmt.Fprintf(out, "StackCheck report — %d running containers\nScore: %d/100 (%s)\nScope: exposure and restart policies. Exit threshold: High.\n", count, r.score, r.grade); err != nil {
		return err
	}
	if len(r.findings) == 0 {
		_, err := fmt.Fprintln(out, "No findings in the checks performed.")
		return err
	}
	if _, err := fmt.Fprintln(out, "\nTop fixes"); err != nil {
		return err
	}
	for i, f := range r.findings {
		level := [...]string{"MEDIUM", "HIGH", "CRITICAL"}[f.level]
		if _, err := fmt.Fprintf(out, "%d. [%s] %s %s: %s\n   Fix: %s\n", i+1, level, f.id, strconv.QuoteToASCII(f.name), f.evidence, f.fix); err != nil {
			return err
		}
	}
	return nil
}
