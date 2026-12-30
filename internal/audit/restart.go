package audit

import (
	"strings"

	"github.com/moby/moby/api/types/container"
)

func restartFindings(c container.InspectResponse) []Finding {
	if !c.HostConfig.RestartPolicy.IsNone() {
		return nil
	}
	labels := c.Config.Labels
	if value, ok := labels["com.docker.compose.oneoff"]; ok && !strings.EqualFold(value, "false") {
		return nil
	}
	if labels["com.docker.compose.service"] == "" && (c.Config.Healthcheck == nil || len(c.Config.Healthcheck.Test) == 0 || c.Config.Healthcheck.Test[0] == "NONE") {
		return nil
	}
	return []Finding{(Finding{ID: "restart-policy", Level: Medium, Evidence: "A service has no restart policy and may stay down after a crash or host restart.", Fix: "For a long-running service, set restart: unless-stopped in Compose. Leave intentional one-off jobs unchanged."}).forContainer(c)}
}
