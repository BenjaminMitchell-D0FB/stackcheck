package audit

import (
	"path"

	"github.com/moby/moby/api/types/container"
)

func hostFindings(c container.InspectResponse) []Finding {
	var results []Finding
	if c.HostConfig.NetworkMode == "host" {
		results = append(results, (Finding{ID: "host-network", Level: Medium, Evidence: "The container shares the host network namespace.", Fix: "Remove network_mode: host and use a bridge network with only the required ports published. Check discovery and multicast requirements first."}).forContainer(c))
	}
	for _, mount := range c.Mounts {
		if mount.Type != "bind" {
			continue
		}
		source := path.Clean(mount.Source)
		if source == "/var/run/docker.sock" || source == "/run/docker.sock" || path.Base(source) == "docker.sock" {
			results = append(results, (Finding{ID: "docker-socket", Level: High, Evidence: "A Docker socket bind mount can grant host-Level control even with :ro.", Fix: "Remove the socket mount unless required. If access is essential, use a proxy restricted to the required read operations."}).forContainer(c))
			break
		}
	}
	return results
}
