package main

import (
	"github.com/moby/moby/api/types/container"
	"reflect"
	"slices"
	"testing"
)

func exampleStack() []container.InspectResponse {
	stack := []container.InspectResponse{withPorts("postgres:16", "0.0.0.0", "::"), withPorts("homeassistant"), withPorts("web")}
	for i, name := range []string{"/postgres", "/homeassistant", "/web"} {
		stack[i].Name = name
		stack[i].Config.Labels = map[string]string{"com.docker.compose.service": name}
		stack[i].HostConfig = &container.HostConfig{RestartPolicy: container.RestartPolicy{Name: "unless-stopped"}}
	}
	stack[1].HostConfig.Privileged = true
	stack[2].HostConfig.RestartPolicy.Name = "no"
	return stack
}

func TestExample(t *testing.T) {
	stack := exampleStack()
	got := audit(stack)
	if got.score != 62 || got.grade != "D" || len(got.findings) != 3 {
		t.Fatalf("unexpected report: %+v", got)
	}
	for i, id := range []string{"database-exposure", "privileged", "restart-policy"} {
		if got.findings[i].id != id {
			t.Fatalf("unexpected order: %+v", got.findings)
		}
	}
	slices.Reverse(stack)
	if !reflect.DeepEqual(got, audit(stack)) {
		t.Fatal("unstable report")
	}
	stack[2].NetworkSettings = withPorts("postgres", "127.0.0.1").NetworkSettings
	stack[1].HostConfig.Privileged = false
	stack[0].HostConfig.RestartPolicy.Name = "unless-stopped"
	if fixed := audit(stack); fixed.score != 100 || len(fixed.findings) != 0 {
		t.Fatalf("fixed stack: %+v", fixed)
	}
	if audit(nil).grade != "" {
		t.Fatal("empty stack graded")
	}
}

func TestCategoryCaps(t *testing.T) {
	stack := exampleStack()
	repeated := slices.Repeat(stack, 10)
	if got := audit(repeated); got.score != 0 {
		t.Fatalf("got %d", got.score)
	}
	if got := audit(slices.Repeat(stack[2:], 10)); got.score != 70 {
		t.Fatalf("reliability cap: %d", got.score)
	}
}
