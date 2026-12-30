package audit

import (
	"testing"

	"github.com/BenjaminMitchell-D0FB/stackcheck/internal/testfixture"
)

func TestPublishedPorts(t *testing.T) {
	for _, tc := range []struct {
		addresses []string
		want      int
	}{
		{nil, 0}, {[]string{"127.0.0.1", "::1"}, 0}, {[]string{"192.168.1.5"}, 0},
		{[]string{"0.0.0.0"}, 1}, {[]string{"::"}, 1}, {[]string{"0.0.0.0", "::"}, 1},
	} {
		if got := len(portFindings(testfixture.WithPorts("web", tc.addresses...))); got != tc.want {
			t.Errorf("%v: got %d, want %d", tc.addresses, got, tc.want)
		}
	}
}
