package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/audit"
	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/testfixture"
)

func TestReportEscapesControlCharacters(t *testing.T) {
	c := testfixture.ExampleStack()
	c[0].Name = "database\x1b[31m"
	var out bytes.Buffer
	if err := WriteText(&out, audit.Run(c)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\x1b") {
		t.Fatal("terminal control sequence leaked")
	}
}
