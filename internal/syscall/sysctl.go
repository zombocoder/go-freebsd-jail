//go:build freebsd

package syscall

import (
	"fmt"
	"syscall"
)

// MapSysctlErrno maps an errno from a sysctl(3) read (the allow.* walk,
// kern.proc.proc). Unlike MapErrno, ENOENT (an OID that does not exist) is
// not ErrNotFound, which callers read as "no such jail" or "end of the jail
// list"; it wraps the errno itself. Other errnos map as in MapErrno.
func MapSysctlErrno(errno syscall.Errno, errmsg string) error {
	if errno == syscall.ENOENT {
		if errmsg == "" {
			return fmt.Errorf("sysctl: %w", errno)
		}
		return fmt.Errorf("sysctl: %s: %w", errmsg, errno)
	}
	return MapErrno(errno, errmsg)
}
