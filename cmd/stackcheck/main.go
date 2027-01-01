package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/audit"
	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/docker"
	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/report"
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
	containers, err := docker.ReadContainers(ctx)
	if err != nil {
		fmt.Fprintln(errOut, "stackcheck:", err)
		return 2
	}
	result := audit.Run(containers)
	if err := report.WriteText(out, result); err != nil {
		fmt.Fprintln(errOut, "stackcheck: cannot write report")
		return 2
	}
	if result.HasAtLeast(audit.High) {
		return 1
	}
	return 0
}
