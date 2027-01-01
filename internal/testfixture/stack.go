// Package testfixture provides synthetic Docker metadata for scanner tests.
package testfixture

import (
	"net/netip"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
)

func WithPorts(image string, addresses ...string) container.InspectResponse {
	c := container.InspectResponse{Config: &container.Config{Image: image}, NetworkSettings: &container.NetworkSettings{Ports: network.PortMap{}}}
	port := network.MustParsePort("5432/tcp")
	for _, address := range addresses {
		c.NetworkSettings.Ports[port] = append(c.NetworkSettings.Ports[port], network.PortBinding{HostIP: netip.MustParseAddr(address), HostPort: "5432"})
	}
	return c
}

func ExampleStack() []container.InspectResponse {
	stack := []container.InspectResponse{WithPorts("postgres:16", "0.0.0.0", "::"), WithPorts("homeassistant"), WithPorts("web")}
	for i, name := range []string{"/postgres", "/homeassistant", "/web"} {
		stack[i].Name = name
		stack[i].Config.Labels = map[string]string{"com.docker.compose.service": name}
		stack[i].HostConfig = &container.HostConfig{RestartPolicy: container.RestartPolicy{Name: "unless-stopped"}}
	}
	stack[1].HostConfig.Privileged = true
	stack[2].HostConfig.RestartPolicy.Name = "no"
	return stack
}
