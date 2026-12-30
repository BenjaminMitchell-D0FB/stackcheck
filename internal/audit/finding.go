package audit

import "github.com/moby/moby/api/types/container"

// Severity orders findings by impact.
type Severity int

const (
	Medium Severity = iota
	High
	Critical
)

// Finding describes one check result and the suggested remedy.
type Finding struct {
	ID       string
	Name     string
	Level    Severity
	Evidence string
	Fix      string
}

func (f Finding) forContainer(c container.InspectResponse) Finding {
	f.Name = c.Name
	return f
}

// String returns the severity label used in reports.
func (s Severity) String() string {
	switch s {
	case Medium:
		return "MEDIUM"
	case High:
		return "HIGH"
	case Critical:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}
