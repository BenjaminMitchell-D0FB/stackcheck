package main

import "github.com/moby/moby/api/types/container"

type severity int

const (
	medium severity = iota
	high
	critical
)

type finding struct {
	id       string
	name     string
	level    severity
	evidence string
	fix      string
}

func (f finding) forContainer(c container.InspectResponse) finding {
	f.name = c.Name
	return f
}
