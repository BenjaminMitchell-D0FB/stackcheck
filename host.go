package main

import (
	"github.com/moby/moby/api/types/container"
	"path"
)

func hostFindings(c container.InspectResponse) []finding {
	var results []finding
	if c.HostConfig.NetworkMode == "host" {
		results = append(results, (finding{id: "host-network", level: medium, evidence: "The container shares the host network namespace.", fix: "Remove network_mode: host and use a bridge network with only the required ports published. Check discovery and multicast requirements first."}).forContainer(c))
	}
	for _, mount := range c.Mounts {
		if mount.Type != "bind" {
			continue
		}
		source := path.Clean(mount.Source)
		if source == "/var/run/docker.sock" || source == "/run/docker.sock" || path.Base(source) == "docker.sock" {
			results = append(results, (finding{id: "docker-socket", level: high, evidence: "A Docker socket bind mount can grant host-level control even with :ro.", fix: "Remove the socket mount unless required. If access is essential, use a proxy restricted to the required read operations."}).forContainer(c))
			break
		}
	}
	return results
}
