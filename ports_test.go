package main

import (
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"net/netip"
	"testing"
)

func withPorts(image string, addresses ...string) container.InspectResponse {
	c := container.InspectResponse{Config: &container.Config{Image: image}, NetworkSettings: &container.NetworkSettings{Ports: network.PortMap{}}}
	port := network.MustParsePort("5432/tcp")
	for _, address := range addresses {
		c.NetworkSettings.Ports[port] = append(c.NetworkSettings.Ports[port], network.PortBinding{HostIP: netip.MustParseAddr(address), HostPort: "5432"})
	}
	return c
}
func TestPublishedPorts(t *testing.T) {
	for _, tc := range []struct {
		addresses []string
		want      int
	}{
		{nil, 0}, {[]string{"127.0.0.1", "::1"}, 0}, {[]string{"192.168.1.5"}, 0},
		{[]string{"0.0.0.0"}, 1}, {[]string{"::"}, 1}, {[]string{"0.0.0.0", "::"}, 1},
	} {
		if got := len(portFindings(withPorts("web", tc.addresses...))); got != tc.want {
			t.Errorf("%v: got %d, want %d", tc.addresses, got, tc.want)
		}
	}
}
