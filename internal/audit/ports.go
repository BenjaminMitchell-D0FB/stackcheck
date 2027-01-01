package audit

import (
	"fmt"
	"strconv"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
)

func portFindings(c container.InspectResponse) []Finding {
	var results []Finding
	for port, bindings := range c.NetworkSettings.Ports {
		seen := map[string]bool{}
		for _, binding := range bindings {
			if seen[binding.HostPort] {
				continue
			}
			host, err := strconv.ParseUint(binding.HostPort, 10, 16)
			if err != nil || host == 0 {
				continue
			}
			ip := binding.HostIP.Unmap()
			if !ip.IsValid() || ip.IsLoopback() || (!ip.IsUnspecified() && !isDatabase(c, port)) {
				continue
			}
			seen[binding.HostPort] = true
			results = append(results, publishedPort(c, port, binding.HostPort))
		}
	}
	return results
}

func publishedPort(c container.InspectResponse, port network.Port, host string) Finding {
	if isDatabase(c, port) {
		return Finding{
			ID: "database-exposure", Level: Critical,
			Evidence: fmt.Sprintf("Database port %s is published on host port %s beyond loopback. Check which clients can reach it.", port, host),
			Fix:      fmt.Sprintf("For local clients use ports: [\"127.0.0.1:%s:%s\"]. For container clients use a shared Docker network and remove the host mapping.", host, port),
		}.forContainer(c)
	}
	return Finding{
		ID: "published-port", Level: Medium,
		Evidence: fmt.Sprintf("Host port %s publishes %s on all interfaces.", host, port),
		Fix:      fmt.Sprintf("If only local clients need it, use ports: [\"127.0.0.1:%s:%s\"]. For container clients, use a shared Docker network and remove the host mapping.", host, port),
	}.forContainer(c)
}
