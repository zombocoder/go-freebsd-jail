//go:build freebsd

package jail

import "github.com/zombocoder/go-freebsd-jail/internal/jailops"

// Create creates a new jail with the given configuration.
// Returns the kernel-assigned JID on success.
// Fails with ErrExists if a jail with the same name already exists.
//
// Required fields: Name, Path.
// Requires root privileges.
func Create(cfg Config) (JID, error) {
	jid, err := jailops.Create(cfg)
	if err != nil {
		return 0, err
	}
	return JID(jid), nil
}

// CreateOrUpdate creates a jail if it doesn't exist, or updates it if it does.
// Returns the JID on success.
//
// Required fields: Name, Path.
// Requires root privileges.
func CreateOrUpdate(cfg Config) (JID, error) {
	jid, err := jailops.CreateOrUpdate(cfg)
	if err != nil {
		return 0, err
	}
	return JID(jid), nil
}

// Update modifies parameters of an existing jail identified by name or JID string.
// Requires root privileges.
func Update(nameOrJID string, cfg Config) error {
	return jailops.Update(nameOrJID, cfg)
}

// Remove removes a jail by name or JID string.
// Idempotent: removing a non-existent jail returns nil.
//
// WARNING: This kills all processes in the jail and removes child jails.
// This is a destructive, irreversible operation.
// Requires root privileges.
func Remove(nameOrJID string) error {
	return jailops.Remove(nameOrJID)
}

// Get retrieves information about a jail by name or JID string.
// Returns ErrNotFound if the jail does not exist.
//
// Get, List, ListAll and Exists read every allow.* parameter the kernel
// exports (Info.Allow), which costs one walk of the sysctl tree under
// security.jail.param.allow per call.
func Get(nameOrJID string) (*Info, error) {
	return jailops.Get(nameOrJID)
}

// List returns all active jails on the system.
func List() ([]Info, error) {
	return jailops.List()
}

// ListAll returns all jails on the system, active and dying (jls -d).
// Info.State is StateActive or StateDying. A dying jail has been removed
// but is still held, for example by a zombie process or by sockets that
// have not finished closing.
func ListAll() ([]Info, error) {
	return jailops.ListAll()
}

// AllowParams returns the sorted full names ("allow.raw_sockets",
// "allow.mount", "allow.mount.devfs", ...) of the allow.* jail parameters
// the running kernel exports, read from the sysctl tree under
// security.jail.param.allow. The set depends on the kernel version and on
// loaded modules (allow.mount.<fs> appears with its file system).
func AllowParams() ([]string, error) {
	return jailops.AllowParams()
}

// Processes returns the pids of the processes whose jail ID is jid, read
// from sysctl kern.proc.proc. Zombies are included: a process killed by
// Remove stays listed (and keeps the jail dying) until its parent reaps
// it; callers that only want live processes must filter. Only processes
// directly in jid are listed, not those in child jails. A jid without a
// jail yields an empty list. jid must be positive (0 is the host).
//
// The kernel only reports processes the caller may see: an unprivileged
// caller can miss other users' processes (security.bsd.see_other_uids)
// and, from inside a jail, processes of other jails
// (security.bsd.see_jail_proc). A root caller on the host sees them all.
func Processes(jid JID) ([]int, error) {
	return jailops.Processes(int(jid))
}

// Exists checks whether a jail exists by name or JID string.
func Exists(nameOrJID string) (bool, error) {
	return jailops.Exists(nameOrJID)
}
