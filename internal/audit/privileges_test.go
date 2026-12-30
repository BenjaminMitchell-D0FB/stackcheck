package audit

import (
	"testing"

	"github.com/moby/moby/api/types/container"
)

func TestPrivileges(t *testing.T) {
	for _, tc := range []struct {
		config container.HostConfig
		ID     string
	}{
		{container.HostConfig{}, ""},
		{container.HostConfig{CapAdd: []string{"NET_BIND_SERVICE"}}, ""},
		{container.HostConfig{Privileged: true, CapAdd: []string{"SYS_ADMIN"}}, "privileged"},
		{container.HostConfig{CapAdd: []string{"CAP_SYS_ADMIN", "sys_admin"}}, "capabilities"},
	} {
		got := privilegeFindings(container.InspectResponse{HostConfig: &tc.config})
		if len(got) == 0 && tc.ID == "" {
			continue
		}
		if len(got) != 1 || got[0].ID != tc.ID {
			t.Errorf("got %v, want %s", got, tc.ID)
		}
	}
}
