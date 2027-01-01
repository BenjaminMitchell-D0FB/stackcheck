package report

import (
	"fmt"
	"io"
	"strconv"

	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/audit"
)

// WriteText renders a completed audit for the terminal.
func WriteText(out io.Writer, r audit.Report) error {
	if r.ContainerCount == 0 {
		_, err := fmt.Fprintln(out, "No running containers. No score calculated.")
		return err
	}
	if _, err := fmt.Fprintf(out, "StackCheck report — %d running containers\nScore: %d/100 (%s)\nScope: exposure and restart policies. Exit threshold: High.\n", r.ContainerCount, r.Score, r.Grade); err != nil {
		return err
	}
	if len(r.Findings) == 0 {
		_, err := fmt.Fprintln(out, "No findings in the checks performed.")
		return err
	}
	if _, err := fmt.Fprintln(out, "\nTop fixes"); err != nil {
		return err
	}
	for i, f := range r.Findings {
		if _, err := fmt.Fprintf(out, "%d. [%s] %s %s: %s\n   Fix: %s\n", i+1, f.Level, f.ID, strconv.QuoteToASCII(f.Name), f.Evidence, f.Fix); err != nil {
			return err
		}
	}
	return nil
}
