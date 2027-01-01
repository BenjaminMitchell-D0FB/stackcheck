package audit

import (
	"reflect"
	"slices"
	"testing"

	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/testfixture"
)

func TestExample(t *testing.T) {
	stack := testfixture.ExampleStack()
	got := Run(stack)
	if got.Score != 62 || got.Grade != "D" || len(got.Findings) != 3 {
		t.Fatalf("unexpected Report: %+v", got)
	}
	for i, ID := range []string{"database-exposure", "privileged", "restart-policy"} {
		if got.Findings[i].ID != ID {
			t.Fatalf("unexpected order: %+v", got.Findings)
		}
	}
	slices.Reverse(stack)
	if !reflect.DeepEqual(got, Run(stack)) {
		t.Fatal("unstable Report")
	}
	stack[2].NetworkSettings = testfixture.WithPorts("postgres", "127.0.0.1").NetworkSettings
	stack[1].HostConfig.Privileged = false
	stack[0].HostConfig.RestartPolicy.Name = "unless-stopped"
	if fixed := Run(stack); fixed.Score != 100 || len(fixed.Findings) != 0 {
		t.Fatalf("fixed stack: %+v", fixed)
	}
	if Run(nil).Grade != "" {
		t.Fatal("empty stack graded")
	}
}

func TestCategoryCaps(t *testing.T) {
	stack := testfixture.ExampleStack()
	repeated := slices.Repeat(stack, 10)
	if got := Run(repeated); got.Score != 0 {
		t.Fatalf("got %d", got.Score)
	}
	if got := Run(slices.Repeat(stack[2:], 10)); got.Score != 70 {
		t.Fatalf("reliability cap: %d", got.Score)
	}
}
