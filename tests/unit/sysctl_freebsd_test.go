//go:build freebsd

package unit

import (
	"errors"
	"syscall"
	"testing"

	"github.com/zombocoder/go-freebsd-jail/internal/c"
	"github.com/zombocoder/go-freebsd-jail/internal/jailerr"
	gjsyscall "github.com/zombocoder/go-freebsd-jail/internal/syscall"
)

// A sysctl walk error must never read as "jail not found": Get/Exists
// would report a missing jail and List would end early.
func TestMapSysctlErrnoENOENTIsNotNotFound(t *testing.T) {
	err := gjsyscall.MapSysctlErrno(syscall.ENOENT, "sysctl(0.4): No such file or directory")
	if err == nil {
		t.Fatal("nil error")
	}
	if errors.Is(err, jailerr.ErrNotFound) {
		t.Errorf("ENOENT from sysctl satisfies ErrNotFound: %v", err)
	}
	if !errors.Is(err, syscall.ENOENT) {
		t.Errorf("errno lost: %v", err)
	}
}

func TestMapSysctlErrnoKeepsOtherSentinels(t *testing.T) {
	for errno, want := range map[syscall.Errno]error{
		syscall.EPERM:  jailerr.ErrPermission,
		syscall.ENOMEM: jailerr.ErrNoMemory,
		syscall.EINVAL: jailerr.ErrInvalidArgument,
	} {
		err := gjsyscall.MapSysctlErrno(errno, "msg")
		if !errors.Is(err, want) {
			t.Errorf("errno %d: %v is not %v", errno, err, want)
		}
		if errors.Is(err, jailerr.ErrNotFound) {
			t.Errorf("errno %d: %v satisfies ErrNotFound", errno, err)
		}
	}
}

// An unknown parameter in a jail_get (e.g. an allow.mount.<fs> whose module
// was unloaded after the sysctl walk) is not "jail not found" / end of list.
func TestJailGetUnknownParamIsNotNotFound(t *testing.T) {
	_, _, err := c.JailGet(c.Param{Name: "lastjid", Value: "0"}, []string{"name", "no.such.param"}, 0)
	if err == nil {
		t.Fatal("expected an error for an unknown parameter")
	}
	if errors.Is(err, jailerr.ErrNotFound) {
		t.Errorf("unknown parameter reported as ErrNotFound: %v", err)
	}
	if !errors.Is(err, jailerr.ErrInvalidArgument) {
		t.Errorf("want ErrInvalidArgument, got %v", err)
	}
}
