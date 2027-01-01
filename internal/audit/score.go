package audit

import (
	"cmp"
	"slices"
	"strings"

	"github.com/moby/moby/api/types/container"
)

// Report contains the ranked findings for a single stack snapshot.
type Report struct {
	ContainerCount int
	Findings       []Finding
	Score          int
	Grade          string
}

// HasAtLeast reports whether the stack meets the chosen severity threshold.
func (r Report) HasAtLeast(threshold Severity) bool {
	for _, f := range r.Findings {
		if f.Level >= threshold {
			return true
		}
	}
	return false
}

// Run evaluates a snapshot without contacting Docker.
func Run(containers []container.InspectResponse) Report {
	r := Report{ContainerCount: len(containers)}
	if len(containers) == 0 {
		return r
	}
	for _, c := range containers {
		c.Name = strings.TrimPrefix(c.Name, "/")
		r.Findings = append(r.Findings, portFindings(c)...)
		r.Findings = append(r.Findings, privilegeFindings(c)...)
		r.Findings = append(r.Findings, hostFindings(c)...)
		r.Findings = append(r.Findings, restartFindings(c)...)
	}
	slices.SortFunc(r.Findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(b.Level, a.Level), cmp.Compare(a.ID, b.ID), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Evidence, b.Evidence))
	})
	var exposure, reliability int
	for _, f := range r.Findings {
		points := [...]int{6, 12, 20}[f.Level]
		if f.ID == "restart-policy" {
			reliability += points
		} else {
			exposure += points
		}
	}
	r.Score = 100 - min(70, exposure) - min(30, reliability)
	switch {
	case r.Score >= 90:
		r.Grade = "A"
	case r.Score >= 80:
		r.Grade = "B"
	case r.Score >= 70:
		r.Grade = "C"
	case r.Score >= 60:
		r.Grade = "D"
	default:
		r.Grade = "F"
	}
	return r
}
