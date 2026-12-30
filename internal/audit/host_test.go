package audit

import (
	"testing"

	"github.com/moby/moby/api/types/container"
)

func TestHostAccess(t *testing.T) {
	c := container.InspectResponse{HostConfig: &container.HostConfig{NetworkMode: "bridge"}, Mounts: []container.MountPoint{{Type: "bind", Source: "/run/other.sock"}}}
	if len(hostFindings(c)) != 0 {
		t.Fatal("unrelated socket or bridge flagged")
	}
	c.HostConfig.NetworkMode = "host"
	c.Mounts[0].Source = "/var/run/docker.sock"
	for _, rw := range []bool{false, true} {
		c.Mounts[0].RW = rw
		got := hostFindings(c)
		if len(got) != 2 || got[0].ID != "host-network" || got[1].ID != "docker-socket" {
			t.Fatalf("got %v", got)
		}
	}
}
