package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"

	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/testfixture"
)

func testEngine(t *testing.T, stack []container.InspectResponse, failInspect bool) {
	t.Helper()
	// macOS limits Unix socket paths to 103 bytes.
	dir, err := os.MkdirTemp("/tmp", "stackcheck-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(dir) })
	path := dir + "/engine.sock"
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCKER_HOST", "unix://"+path)
	list := make([]container.Summary, len(stack))
	items := map[string]container.InspectResponse{}
	for i, c := range stack {
		c.ID = strings.Repeat(string(rune('a'+i)), 64)
		c.State = &container.State{Running: true}
		c.Config.Env = []string{"PASSWORD=private-fixture"}
		list[i].ID = c.ID
		items[c.ID] = c
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_ping" && (r.Method == "HEAD" || r.Method == "GET") {
			w.Header().Set("Api-Version", "1.47")
			return
		}
		if r.Method != "GET" || r.URL.Query().Get("all") != "" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/containers/json") {
			json.NewEncoder(w).Encode(list)
			return
		}
		for id, c := range items {
			if strings.HasSuffix(r.URL.Path, "/containers/"+id+"/json") {
				if failInspect {
					http.Error(w, "private-fixture", 500)
					return
				}
				json.NewEncoder(w).Encode(c)
				return
			}
		}
		t.Errorf("unexpected request: %s", r.URL)
		w.WriteHeader(404)
	})}
	go server.Serve(listener)
	t.Cleanup(func() { server.Close() })
}

func TestScanOverUnixSocket(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stack []container.InspectResponse
		fail  bool
		code  int
		want  string
	}{
		{"example", testfixture.ExampleStack(), false, 1, "Score: 62/100 (D)"},
		{"empty", nil, false, 0, "No running containers"},
		{"medium", testfixture.ExampleStack()[2:], false, 0, "[MEDIUM]"},
		{"failure", testfixture.ExampleStack(), true, 2, "inspection failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testEngine(t, tc.stack, tc.fail)
			var out, errOut bytes.Buffer
			code := run([]string{"scan"}, &out, &errOut)
			output := out.String() + errOut.String()
			if code != tc.code || !strings.Contains(output, tc.want) || strings.Contains(output, "private-fixture") {
				t.Fatalf("exit %d: %s", code, output)
			}
			if tc.fail && out.Len() != 0 {
				t.Fatal("partial scan reported as complete")
			}
		})
	}
}

func TestCleanScan(t *testing.T) {
	stack := testfixture.ExampleStack()[2:]
	stack[0].HostConfig.RestartPolicy.Name = "unless-stopped"
	testEngine(t, stack, false)
	var out, errOut bytes.Buffer
	if code := run([]string{"scan"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Score: 100/100 (A)") {
		t.Fatalf("exit %d: %s %s", code, out.String(), errOut.String())
	}
}
