package main

import (
	"github.com/moby/moby/api/types/container"
	"testing"
)

func TestPrivileges(t *testing.T) {
	for _, tc := range []struct {
		config container.HostConfig
		id     string
	}{
		{container.HostConfig{}, ""},
		{container.HostConfig{CapAdd: []string{"NET_BIND_SERVICE"}}, ""},
		{container.HostConfig{Privileged: true, CapAdd: []string{"SYS_ADMIN"}}, "privileged"},
		{container.HostConfig{CapAdd: []string{"CAP_SYS_ADMIN", "sys_admin"}}, "capabilities"},
	} {
		got := privilegeFindings(container.InspectResponse{HostConfig: &tc.config})
		if len(got) == 0 && tc.id == "" {
			continue
		}
		if len(got) != 1 || got[0].id != tc.id {
			t.Errorf("got %v, want %s", got, tc.id)
		}
	}
}
