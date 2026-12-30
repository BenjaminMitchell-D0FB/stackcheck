package main

import (
	"cmp"
	"github.com/moby/moby/api/types/container"
	"slices"
	"strings"
)

type report struct {
	findings []finding
	score    int
	grade    string
}

func audit(containers []container.InspectResponse) report {
	var r report
	if len(containers) == 0 {
		return r
	}
	for _, c := range containers {
		c.Name = strings.TrimPrefix(c.Name, "/")
		r.findings = append(r.findings, portFindings(c)...)
		r.findings = append(r.findings, privilegeFindings(c)...)
		r.findings = append(r.findings, hostFindings(c)...)
		r.findings = append(r.findings, restartFindings(c)...)
	}
	slices.SortFunc(r.findings, func(a, b finding) int {
		return cmp.Or(cmp.Compare(b.level, a.level), cmp.Compare(a.id, b.id), cmp.Compare(a.name, b.name), cmp.Compare(a.evidence, b.evidence))
	})
	var exposure, reliability int
	for _, f := range r.findings {
		points := [...]int{6, 12, 20}[f.level]
		if f.id == "restart-policy" {
			reliability += points
		} else {
			exposure += points
		}
	}
	r.score = 100 - min(70, exposure) - min(30, reliability)
	switch {
	case r.score >= 90:
		r.grade = "A"
	case r.score >= 80:
		r.grade = "B"
	case r.score >= 70:
		r.grade = "C"
	case r.score >= 60:
		r.grade = "D"
	default:
		r.grade = "F"
	}
	return r
}
