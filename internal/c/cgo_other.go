//go:build !freebsd

package c

import "github.com/zombocoder/go-freebsd-jail/internal/jailerr"

// Param represents a jail parameter for the C layer.
type Param struct {
	Name   string
	Value  string
	IsBool bool
}

// Jail operation flags.
const (
	FlagCreate = 0x01
	FlagUpdate = 0x02
	FlagDying  = 0x08
)

func JailSet(params []Param, flags int) (int, error) {
	return -1, jailerr.ErrNotSupported
}

func JailGet(key Param, names []string, flags int) (int, map[string]string, error) {
	return -1, nil, jailerr.ErrNotSupported
}

func JailRemove(jid int) error {
	return jailerr.ErrNotSupported
}

func JailAttach(jid int) error {
	return jailerr.ErrNotSupported
}

func MountDevFS(path string, ruleset int) error {
	return jailerr.ErrNotSupported
}

func Unmount(path string, force bool) error {
	return jailerr.ErrNotSupported
}

func AllowOIDs() ([]string, error) {
	return nil, jailerr.ErrNotSupported
}

func JailPIDs(jid int) ([]int, error) {
	return nil, jailerr.ErrNotSupported
}
