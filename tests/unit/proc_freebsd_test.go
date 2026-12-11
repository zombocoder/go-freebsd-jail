//go:build freebsd

package unit

import (
	"errors"
	"strings"
	"testing"

	"github.com/zombocoder/go-freebsd-jail/jail"
)

func TestProcessesRejectsNonJailJID(t *testing.T) {
	for _, jid := range []jail.JID{0, -1} {
		pids, err := jail.Processes(jid)
		if !errors.Is(err, jail.ErrInvalidArgument) {
			t.Errorf("Processes(%d) = %v, %v; want ErrInvalidArgument", jid, pids, err)
		}
		var opErr *jail.OperationError
		if !errors.As(err, &opErr) {
			t.Errorf("Processes(%d): error %T is not *OperationError", jid, err)
		}
	}
}

// A jid no jail has: no processes, no error.
func TestProcessesUnknownJID(t *testing.T) {
	pids, err := jail.Processes(jail.JID(1 << 30))
	if err != nil || len(pids) != 0 {
		t.Errorf("Processes(unused jid) = %v, %v; want empty, nil", pids, err)
	}
}

// Reading the sysctl tree needs no privilege.
func TestAllowParamsUnprivileged(t *testing.T) {
	names, err := jail.AllowParams()
	if err != nil {
		t.Fatalf("AllowParams: %v", err)
	}
	seen := map[string]bool{}
	for i, n := range names {
		if !strings.HasPrefix(n, "allow.") || strings.HasSuffix(n, ".") {
			t.Errorf("bad name %q", n)
		}
		if i > 0 && names[i-1] >= n {
			t.Errorf("not sorted/unique at %d: %q >= %q", i, names[i-1], n)
		}
		seen[n] = true
	}
	for _, want := range []string{"allow.raw_sockets", "allow.suser", "allow.mount", "allow.set_hostname"} {
		if !seen[want] {
			t.Errorf("AllowParams missing %q (got %v)", want, names)
		}
	}
}
