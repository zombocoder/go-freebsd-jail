package param

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/zombocoder/go-freebsd-jail/internal/jailerr"
	"github.com/zombocoder/go-freebsd-jail/internal/types"
	"github.com/zombocoder/go-freebsd-jail/internal/validate"
)

// reservedParams are params managed by Config fields and cannot be overridden via RawParams.
var reservedParams = map[string]bool{
	"name": true, "path": true, "host.hostname": true,
	"persist": true, "nopersist": true,
	"vnet": true, "novnet": true,
	"vnet.interface": true,
	"ip4.addr":       true, "ip6.addr": true,
	"children.max": true, "devfs_ruleset": true,
	"jid": true, "lastjid": true,
}

// ConfigToParams converts a Config to a list of Params for the C layer.
func ConfigToParams(cfg types.Config) ([]Param, error) {
	var params []Param

	if cfg.Name != "" {
		if err := validate.JailName(cfg.Name); err != nil {
			return nil, err
		}
		params = append(params, Param{Name: "name", Value: cfg.Name})
	}

	if cfg.Path != "" {
		if err := validate.Path(cfg.Path); err != nil {
			return nil, err
		}
		params = append(params, Param{Name: "path", Value: cfg.Path})
	}

	if cfg.Hostname != "" {
		if err := validate.Hostname(cfg.Hostname); err != nil {
			return nil, err
		}
		params = append(params, Param{Name: "host.hostname", Value: cfg.Hostname})
	}

	if cfg.Persist {
		params = append(params, Param{Name: "persist", IsBool: true})
	}

	if cfg.VNET {
		params = append(params, Param{Name: "vnet", IsBool: true})
	}

	// vnet.interface is a jail(8) pseudo-parameter, not a kernel one:
	// jail_set(2) rejects it. The names are only validated here; the
	// interfaces are moved with SIOCSIFVNET after the jail exists.
	for _, iface := range cfg.VNETInterface {
		if err := validate.InterfaceName(iface); err != nil {
			return nil, err
		}
	}

	if len(cfg.IP4) > 0 {
		for _, addr := range cfg.IP4 {
			if err := validate.IPAddress(addr); err != nil {
				return nil, err
			}
		}
		params = append(params, Param{Name: "ip4.addr", Value: strings.Join(cfg.IP4, ",")})
	}

	if len(cfg.IP6) > 0 {
		for _, addr := range cfg.IP6 {
			if err := validate.IPAddress(addr); err != nil {
				return nil, err
			}
		}
		params = append(params, Param{Name: "ip6.addr", Value: strings.Join(cfg.IP6, ",")})
	}

	// mount.devfs is a jail(8) pseudo-parameter; the kernel rejects it.
	// jailops mounts devfs itself before creating the jail.

	if cfg.DevFSRuleset != nil {
		params = append(params, Param{Name: "devfs_ruleset", Value: strconv.Itoa(*cfg.DevFSRuleset)})
	}

	params = appendAllowParams(params, cfg.Allow)

	if cfg.Limits.ChildrenMax != nil {
		params = append(params, Param{Name: "children.max", Value: strconv.Itoa(*cfg.Limits.ChildrenMax)})
	}

	for k, v := range cfg.RawParams {
		if reservedParams[k] {
			return nil, &jailerr.ValidationError{
				Field: "RawParams",
				Value: k,
				Err:   fmt.Errorf("parameter %q is reserved and cannot be set via RawParams", k),
			}
		}
		if v == "" {
			params = append(params, Param{Name: k, IsBool: true})
		} else {
			params = append(params, Param{Name: k, Value: v})
		}
	}

	return params, nil
}

func appendAllowParams(params []Param, allow types.AllowConfig) []Param {
	if allow.RawSockets {
		params = append(params, Param{Name: "allow.raw_sockets", IsBool: true})
	}
	if allow.Mount {
		params = append(params, Param{Name: "allow.mount", IsBool: true})
	}
	if allow.MountDevFS {
		params = append(params, Param{Name: "allow.mount.devfs", IsBool: true})
	}
	if allow.MountNullFS {
		params = append(params, Param{Name: "allow.mount.nullfs", IsBool: true})
	}
	if allow.MountProcFS {
		params = append(params, Param{Name: "allow.mount.procfs", IsBool: true})
	}
	if allow.MountTmpFS {
		params = append(params, Param{Name: "allow.mount.tmpfs", IsBool: true})
	}
	if allow.SysVIPC {
		params = append(params, Param{Name: "allow.sysvipc", IsBool: true})
	}
	if allow.SetHostname {
		params = append(params, Param{Name: "allow.set_hostname", IsBool: true})
	}
	if allow.Chflags {
		params = append(params, Param{Name: "allow.chflags", IsBool: true})
	}
	if allow.SocketAF {
		params = append(params, Param{Name: "allow.socket_af", IsBool: true})
	}
	return params
}

// ValuesToInfo converts a map of param name->value from JailGet into an Info struct.
// Booleans are expected as jailparam_export(3) renders them ("true"/"false").
// Every allow.* key fills Info.Allow; Info.Params keeps only the parameters
// listed by StandardGetParams.
func ValuesToInfo(jid int, values map[string]string) *types.Info {
	info := &types.Info{
		JID:           types.JID(jid),
		Name:          values["name"],
		Path:          values["path"],
		Hostname:      values["host.hostname"],
		Params:        make(map[string]string, len(values)),
		Allow:         make(map[string]bool),
		SecureLevel:   atoi(values["securelevel"]),
		ChildrenMax:   atoi(values["children.max"]),
		EnforceStatfs: atoi(values["enforce_statfs"]),
		DevfsRuleset:  atoi(values["devfs_ruleset"]),
		Persist:       isTrue(values["persist"]),
	}

	for k, v := range values {
		if name, ok := strings.CutPrefix(k, "allow."); ok && name != "" {
			info.Allow[name] = isTrue(v)
			if !standardParams[k] {
				continue
			}
		}
		info.Params[k] = v
	}

	if ip4 := values["ip4.addr"]; ip4 != "" {
		info.IP4 = strings.Split(ip4, ",")
	}
	if ip6 := values["ip6.addr"]; ip6 != "" {
		info.IP6 = strings.Split(ip6, ",")
	}

	if vnet := values["vnet"]; vnet == "new" || vnet == "inherit" {
		info.VNET = vnet == "new"
	}

	if isTrue(values["dying"]) {
		info.State = types.StateDying
	} else {
		info.State = types.StateActive
	}

	return info
}

// isTrue reports whether an exported boolean value is set. libjail exports
// booleans as "true"/"false"; "1" is accepted as well.
func isTrue(v string) bool {
	return v == "true" || v == "1"
}

// atoi parses an exported integer parameter; a missing or malformed value
// yields 0.
func atoi(v string) int {
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}

// allowOIDPrefix is the sysctl node under which the kernel exports the
// allow.* jail parameters.
const allowOIDPrefix = "security.jail.param.allow."

// AllowParamName converts a sysctl OID name under security.jail.param.allow
// to the jail parameter name ("security.jail.param.allow.raw_sockets" ->
// "allow.raw_sockets"). A boolean that is also a node, like allow.mount,
// is exported with a trailing dot ("security.jail.param.allow.mount.");
// the dot is dropped. ok is false for names outside the allow node.
func AllowParamName(oid string) (name string, ok bool) {
	rest, found := strings.CutPrefix(oid, allowOIDPrefix)
	rest = strings.TrimSuffix(rest, ".")
	if !found || rest == "" {
		return "", false
	}
	return "allow." + rest, true
}

// NormalizeAllowParams maps sysctl OID names to allow.* parameter names
// (see AllowParamName), dropping other names, and returns them sorted and
// without duplicates.
func NormalizeAllowParams(oids []string) []string {
	seen := make(map[string]bool, len(oids))
	names := make([]string, 0, len(oids))
	for _, oid := range oids {
		name, ok := AllowParamName(oid)
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

var standardParams = func() map[string]bool {
	m := make(map[string]bool)
	for _, n := range StandardGetParams() {
		m[n] = true
	}
	return m
}()

// StandardGetParams returns the list of standard parameter names to fetch with JailGet.
func StandardGetParams() []string {
	return []string{
		"name",
		"path",
		"host.hostname",
		"ip4.addr",
		"ip6.addr",
		"vnet",
		"dying",
		"persist",
		"children.max",
		"devfs_ruleset",
		"allow.raw_sockets",
		"allow.mount",
		"allow.sysvipc",
		"allow.set_hostname",
		"allow.chflags",
		"allow.socket_af",
		"enforce_statfs",
		"securelevel",
	}
}
