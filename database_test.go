package main

import "testing"

func TestDatabaseExposure(t *testing.T) {
	for _, tc := range []struct{ image, ip, id string }{
		{"postgres:16", "0.0.0.0", "database-exposure"},
		{"registry.example:5000/db/postgres:17", "192.168.1.8", "database-exposure"},
		{"postgres", "127.0.0.1", ""},
		{"web", "0.0.0.0", "published-port"},
		{"web", "192.168.1.8", ""},
	} {
		got := portFindings(withPorts(tc.image, tc.ip))
		if tc.id == "" && len(got) == 0 {
			continue
		}
		if len(got) != 1 || got[0].id != tc.id {
			t.Errorf("%s %s: got %v, want %s", tc.image, tc.ip, got, tc.id)
		}
	}
}
