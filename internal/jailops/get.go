//go:build freebsd

package jailops

import (
	"errors"
	"strconv"

	"github.com/zombocoder/go-freebsd-jail/internal/c"
	"github.com/zombocoder/go-freebsd-jail/internal/jailerr"
	"github.com/zombocoder/go-freebsd-jail/internal/param"
	"github.com/zombocoder/go-freebsd-jail/internal/types"
)

// Get retrieves information about a jail by name or JID string.
func Get(nameOrJID string) (*types.Info, error) {
	if nameOrJID == "" {
		return nil, &jailerr.OperationError{Op: "get", Jail: nameOrJID, Err: jailerr.ErrInvalidArgument}
	}

	key := buildKey(nameOrJID)
	names, err := getParamNames()
	if err != nil {
		return nil, &jailerr.OperationError{Op: "get", Jail: nameOrJID, Err: err}
	}

	jid, values, err := c.JailGet(key, names, 0)
	if err != nil {
		return nil, &jailerr.OperationError{Op: "get", Jail: nameOrJID, Err: err}
	}

	info := param.ValuesToInfo(jid, values)
	return info, nil
}

// List returns all active jails by iterating with the lastjid parameter.
func List() ([]types.Info, error) {
	return list("list", 0)
}

// ListAll returns active and dying jails (jail_get with JAIL_DYING).
func ListAll() ([]types.Info, error) {
	return list("list_all", c.FlagDying)
}

func list(op string, flags int) ([]types.Info, error) {
	var jails []types.Info
	lastjid := 0

	names, err := getParamNames()
	if err != nil {
		return nil, &jailerr.OperationError{Op: op, Jail: "", Err: err}
	}

	for {
		key := c.Param{Name: "lastjid", Value: strconv.Itoa(lastjid)}
		jid, values, err := c.JailGet(key, names, flags)
		if err != nil {
			if errors.Is(err, jailerr.ErrNotFound) {
				break // no more jails
			}
			return nil, &jailerr.OperationError{Op: op, Jail: "", Err: err}
		}

		info := param.ValuesToInfo(jid, values)
		jails = append(jails, *info)
		lastjid = jid
	}

	return jails, nil
}

// getParamNames returns the standard parameters plus every allow.* the
// running kernel exports.
func getParamNames() ([]string, error) {
	allow, err := allowParams()
	if err != nil {
		return nil, err
	}
	names := param.StandardGetParams()
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		seen[n] = true
	}
	for _, n := range allow {
		if !seen[n] {
			names = append(names, n)
		}
	}
	return names, nil
}

func allowParams() ([]string, error) {
	oids, err := c.AllowOIDs()
	if err != nil {
		return nil, err
	}
	return param.NormalizeAllowParams(oids), nil
}

// AllowParams returns the sorted names of the allow.* jail parameters the
// running kernel exports.
func AllowParams() ([]string, error) {
	names, err := allowParams()
	if err != nil {
		return nil, &jailerr.OperationError{Op: "allow_params", Err: err}
	}
	return names, nil
}

// Processes returns the pids of every process whose jail is jid, zombies
// included.
func Processes(jid int) ([]int, error) {
	j := strconv.Itoa(jid)
	if jid <= 0 {
		return nil, &jailerr.OperationError{Op: "processes", Jail: j, Err: jailerr.ErrInvalidArgument}
	}
	pids, err := c.JailPIDs(jid)
	if err != nil {
		return nil, &jailerr.OperationError{Op: "processes", Jail: j, Err: err}
	}
	return pids, nil
}

// Exists checks whether a jail exists by name or JID string.
func Exists(nameOrJID string) (bool, error) {
	_, err := Get(nameOrJID)
	if err != nil {
		if errors.Is(err, jailerr.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func buildKey(nameOrJID string) c.Param {
	if _, err := strconv.Atoi(nameOrJID); err == nil {
		return c.Param{Name: "jid", Value: nameOrJID}
	}
	return c.Param{Name: "name", Value: nameOrJID}
}
