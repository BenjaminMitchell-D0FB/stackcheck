package main

import (
	"github.com/moby/moby/api/types/container"
	"sort"
	"strings"
)

func privilegeFindings(c container.InspectResponse) []finding {
	if c.HostConfig.Privileged {
		return []finding{(finding{id: "privileged", level: high, evidence: "Privileged mode grants broad access to host devices and kernel features.", fix: "Remove privileged: true and map only the devices and capabilities the service needs."}).forContainer(c)}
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
	return []finding{(finding{id: "capabilities", level: high, evidence: "High-risk capabilities explicitly added: " + strings.Join(risky, ", ") + ".", fix: "Remove these entries from cap_add and grant only the permissions required by the service."}).forContainer(c)}
}
