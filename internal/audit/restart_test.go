package audit

import (
	"testing"

	"github.com/moby/moby/api/types/container"
)

func TestRestartPolicy(t *testing.T) {
	c := container.InspectResponse{Config: &container.Config{}, HostConfig: &container.HostConfig{}}
	if len(restartFindings(c)) != 0 {
		t.Fatal("unclassified job flagged")
	}
	c.Config.Labels = map[string]string{"com.docker.compose.service": "web", "com.docker.compose.oneoff": "False"}
	if len(restartFindings(c)) != 1 {
		t.Fatal("missing policy not reported")
	}
	c.Config.Labels["com.docker.compose.oneoff"] = "True"
	if len(restartFindings(c)) != 0 {
		t.Fatal("one-off flagged")
	}
	c.Config.Labels["com.docker.compose.oneoff"] = "False"
	c.HostConfig.RestartPolicy.Name = "unless-stopped"
	if len(restartFindings(c)) != 0 {
		t.Fatal("restart policy ignored")
	}
}
