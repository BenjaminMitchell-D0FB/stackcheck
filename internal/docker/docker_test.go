package docker

import (
	"context"
	"testing"
)

func TestLocalDockerOnly(t *testing.T) {
	for _, host := range []string{"tcp://example.invalid:2375", "ssh://host", "unix://remote/socket", "unix:relative", "unix:///tmp/socket?query=1"} {
		t.Setenv("DOCKER_HOST", host)
		if _, err := dockerHost(); err == nil {
			t.Errorf("accepted %q", host)
		}
	}
	t.Setenv("DOCKER_HOST", "unix://"+t.TempDir()+"/missing.sock")
	if _, err := ReadContainers(context.Background()); err == nil {
		t.Fatal("missing socket reported success")
	}
}
