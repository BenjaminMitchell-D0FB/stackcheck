package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	t.Setenv("DOCKER_HOST", "tcp://user:secret@example.invalid")
	for _, tc := range []struct {
		args []string
		code int
	}{
		{nil, 2}, {[]string{"scan", "--json"}, 2}, {[]string{"--help"}, 0}, {[]string{"scan"}, 2},
	} {
		var out, errOut bytes.Buffer
		if got := run(tc.args, &out, &errOut); got != tc.code {
			t.Errorf("%v: got %d", tc.args, got)
		}
		if strings.Contains(out.String()+errOut.String(), "secret") {
			t.Fatal("credentials leaked")
		}
	}
}
