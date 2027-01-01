package audit

import (
	"sort"
	"strings"

	"github.com/moby/moby/api/types/container"
)

func privilegeFindings(c container.InspectResponse) []Finding {
	if c.HostConfig.Privileged {
		return []Finding{(Finding{ID: "privileged", Level: High, Evidence: "Privileged mode grants broad access to host devices and kernel features.", Fix: "Remove privileged: true and map only the devices and capabilities the service needs."}).forContainer(c)}
	}
	seen := map[string]bool{}
	var risky []string
	for _, capability := range c.HostConfig.CapAdd {
		cap := strings.TrimPrefix(strings.ToUpper(capability), "CAP_")
		switch cap {
		case "ALL", "SYS_ADMIN", "SYS_MODULE", "SYS_RAWIO", "SYS_PTRACE", "DAC_READ_SEARCH", "BPF":
			if !seen[cap] {
				risky = append(risky, cap)
				seen[cap] = true
			}
		}
	}
	if len(risky) == 0 {
		return nil
	}
	sort.Strings(risky)
	return []Finding{(Finding{ID: "capabilities", Level: High, Evidence: "High-risk capabilities explicitly added: " + strings.Join(risky, ", ") + ".", Fix: "Remove these entries from cap_add and grant only the permissions required by the service."}).forContainer(c)}
}
