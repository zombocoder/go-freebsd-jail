//go:build e2e && freebsd

package e2e

import (
	"fmt"
	"os"
	osexec "os/exec"
	"slices"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zombocoder/go-freebsd-jail/jail"
)

func intPtr(v int) *int { return &v }

func findJail(list []jail.Info, jid jail.JID) (jail.Info, bool) {
	for _, j := range list {
		if j.JID == jid {
			return j, true
		}
	}
	return jail.Info{}, false
}

func TestAllowParamsKernel(t *testing.T) {
	names, err := jail.AllowParams()
	if err != nil {
		t.Fatalf("AllowParams: %v", err)
	}
	if !sort.StringsAreSorted(names) {
		t.Errorf("not sorted: %v", names)
	}
	for _, want := range []string{"allow.raw_sockets", "allow.suser", "allow.mount", "allow.set_hostname"} {
		if !slices.Contains(names, want) {
			t.Errorf("AllowParams lacks %q: %v", want, names)
		}
	}
	for _, n := range names {
		if !strings.HasPrefix(n, "allow.") || strings.HasSuffix(n, ".") {
			t.Errorf("malformed name %q", n)
		}
	}
}

func TestInfoTypedFields(t *testing.T) {
	skipIfNotRoot(t)

	name := fmt.Sprintf("gotest-v12-info-%d", os.Getpid())
	t.Cleanup(func() { _ = jail.Remove(name) })

	jid, err := jail.Create(jail.Config{
		Name:         name,
		Path:         vnetJailPath,
		Persist:      true,
		VNET:         true,
		DevFSRuleset: intPtr(4),
		Allow:        jail.AllowConfig{RawSockets: true, SysVIPC: true},
		Limits:       jail.LimitConfig{ChildrenMax: intPtr(0)},
		RawParams: map[string]string{
			"allow.set_hostname": "false",
			"allow.mount":        "false",
			"securelevel":        "1",
			"enforce_statfs":     "2",
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	allowNames, err := jail.AllowParams()
	if err != nil {
		t.Fatalf("AllowParams: %v", err)
	}

	check := func(src string, info jail.Info) {
		t.Helper()
		if info.JID != jid || info.Name != name || !info.VNET {
			t.Errorf("%s: jid=%d name=%q vnet=%v", src, info.JID, info.Name, info.VNET)
		}
		if info.State != jail.StateActive {
			t.Errorf("%s: State = %q, want active", src, info.State)
		}
		if info.SecureLevel != 1 || info.ChildrenMax != 0 || info.EnforceStatfs != 2 ||
			info.DevfsRuleset != 4 || !info.Persist {
			t.Errorf("%s: securelevel=%d children.max=%d enforce_statfs=%d devfs_ruleset=%d persist=%v; want 1 0 2 4 true",
				src, info.SecureLevel, info.ChildrenMax, info.EnforceStatfs, info.DevfsRuleset, info.Persist)
		}
		for k, want := range map[string]bool{
			"raw_sockets": true, "sysvipc": true, "set_hostname": false, "mount": false,
		} {
			got, ok := info.Allow[k]
			if !ok || got != want {
				t.Errorf("%s: Allow[%q] = %v (present %v), want %v", src, k, got, ok, want)
			}
		}
		var keys []string
		for k := range info.Allow {
			keys = append(keys, "allow."+k)
		}
		sort.Strings(keys)
		if !slices.Equal(keys, allowNames) {
			t.Errorf("%s: Allow keys %v\n want AllowParams %v", src, keys, allowNames)
		}
	}

	info, err := jail.Get(name)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	check("Get", *info)
	t.Logf("Allow: %v", info.Allow)

	list, err := jail.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if li, ok := findJail(list, jid); !ok {
		t.Errorf("List lacks jid %d", jid)
	} else {
		check("List", li)
	}

	all, err := jail.ListAll()
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if li, ok := findJail(all, jid); !ok {
		t.Errorf("ListAll lacks jid %d", jid)
	} else {
		check("ListAll", li)
	}
}

// startInJail runs /bin/sleep inside the jail through jexec(8), which
// attaches and then execs, so the returned process is the jailed one.
// The process is a child of the test and is not reaped until Wait.
func startInJail(t *testing.T, name string) *osexec.Cmd {
	t.Helper()
	cmd := osexec.Command("/usr/sbin/jexec", name, "/bin/sleep", "300")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start jexec: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return cmd
}

func waitPID(t *testing.T, jid jail.JID, pid int, present bool) []int {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		pids, err := jail.Processes(jid)
		if err != nil {
			t.Fatalf("Processes(%d): %v", jid, err)
		}
		if slices.Contains(pids, pid) == present {
			return pids
		}
		if time.Now().After(deadline) {
			t.Fatalf("Processes(%d) = %v: pid %d present=%v not reached", jid, pids, pid, present)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func checkListAllSuperset(t *testing.T) []jail.Info {
	t.Helper()
	// ListAll first: a jail can only move from active to dying/gone
	// between the calls, never the other way.
	all, err := jail.ListAll()
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	list, err := jail.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, j := range all {
		if j.State != jail.StateActive && j.State != jail.StateDying {
			t.Errorf("ListAll jid %d: State %q", j.JID, j.State)
		}
	}
	for _, j := range list {
		if j.State != jail.StateActive {
			t.Errorf("List jid %d: State %q, want active", j.JID, j.State)
		}
		if _, ok := findJail(all, j.JID); !ok {
			// created after ListAll: tolerate only jails other tests own
			if strings.HasPrefix(j.Name, "gotest-v12-") {
				t.Errorf("List jid %d (%s) missing from ListAll", j.JID, j.Name)
			}
		}
	}
	return all
}

func TestProcessesAndDying(t *testing.T) {
	skipIfNotRoot(t)

	name := fmt.Sprintf("gotest-v12-proc-%d", os.Getpid())
	t.Cleanup(func() { _ = jail.Remove(name) })

	jid, err := jail.Create(jail.Config{
		Name:    name,
		Path:    vnetJailPath,
		Persist: true,
		VNET:    true,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	pids, err := jail.Processes(jid)
	if err != nil {
		t.Fatalf("Processes: %v", err)
	}
	if len(pids) != 0 {
		t.Fatalf("Processes of an empty persist jail = %v, want none", pids)
	}

	// A process enters, is listed, is killed and reaped, and leaves.
	cmd := startInJail(t, name)
	pid := cmd.Process.Pid
	pids = waitPID(t, jid, pid, true)
	if len(pids) != 1 {
		t.Errorf("Processes = %v, want only %d", pids, pid)
	}
	if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatalf("kill: %v", err)
	}
	_ = cmd.Wait()
	waitPID(t, jid, pid, false)

	// A second process is killed by Remove but not reaped: as a zombie it
	// is still listed by Processes and keeps the removed jail dying.
	cmd = startInJail(t, name)
	pid = cmd.Process.Pid
	waitPID(t, jid, pid, true)

	if err := jail.Remove(name); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if ok, err := jail.Exists(name); err != nil || ok {
		t.Errorf("Exists after Remove = %v, %v; want false", ok, err)
	}
	list, err := jail.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if _, ok := findJail(list, jid); ok {
		t.Errorf("List still shows removed jid %d", jid)
	}

	all := checkListAllSuperset(t)
	d, ok := findJail(all, jid)
	if !ok {
		t.Fatalf("ListAll lacks removed jid %d while its process is unreaped", jid)
	}
	if d.State != jail.StateDying || d.Name != name {
		t.Errorf("ListAll jid %d: name %q state %q, want %q dying", jid, d.Name, d.State, name)
	}
	if pids := waitPID(t, jid, pid, true); len(pids) != 1 {
		t.Errorf("Processes of dying jail = %v, want only %d", pids, pid)
	}

	// Reap it: the jail goes away (VNET teardown may take a moment).
	if err := cmd.Wait(); err == nil {
		t.Errorf("jailed sleep exited cleanly; want killed by Remove")
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		all = checkListAllSuperset(t)
		if _, ok := findJail(all, jid); !ok {
			break
		}
		if time.Now().After(deadline) {
			t.Errorf("jid %d still dying 60s after its last process was reaped", jid)
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if pids, err := jail.Processes(jid); err != nil || len(pids) != 0 {
		t.Errorf("Processes after reap = %v, %v; want none", pids, err)
	}
}
