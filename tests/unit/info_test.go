package unit

import (
	"reflect"
	"testing"

	"github.com/zombocoder/go-freebsd-jail/internal/param"
	"github.com/zombocoder/go-freebsd-jail/internal/types"
)

// values as jailparam_export(3) renders them: booleans are "true"/"false".
func typedValues() map[string]string {
	return map[string]string{
		"name":              "web",
		"path":              "/",
		"host.hostname":     "web.example",
		"vnet":              "new",
		"dying":             "false",
		"persist":           "true",
		"securelevel":       "1",
		"children.max":      "0",
		"enforce_statfs":    "2",
		"devfs_ruleset":     "4",
		"allow.raw_sockets": "true",
		"allow.mount":       "false",
		"allow.mount.devfs": "true",
		"allow.suser":       "true",
		"allow.sysvipc":     "false",
		"allow.mlock":       "false",
	}
}

func TestValuesToInfo_TypedFields(t *testing.T) {
	info := param.ValuesToInfo(7, typedValues())

	wantAllow := map[string]bool{
		"raw_sockets": true,
		"mount":       false,
		"mount.devfs": true,
		"suser":       true,
		"sysvipc":     false,
		"mlock":       false,
	}
	if !reflect.DeepEqual(info.Allow, wantAllow) {
		t.Errorf("Allow = %v, want %v", info.Allow, wantAllow)
	}
	if info.SecureLevel != 1 {
		t.Errorf("SecureLevel = %d, want 1", info.SecureLevel)
	}
	if info.ChildrenMax != 0 {
		t.Errorf("ChildrenMax = %d, want 0", info.ChildrenMax)
	}
	if info.EnforceStatfs != 2 {
		t.Errorf("EnforceStatfs = %d, want 2", info.EnforceStatfs)
	}
	if info.DevfsRuleset != 4 {
		t.Errorf("DevfsRuleset = %d, want 4", info.DevfsRuleset)
	}
	if !info.Persist {
		t.Error("Persist = false, want true")
	}
	if info.State != types.StateActive {
		t.Errorf("State = %q, want %q", info.State, types.StateActive)
	}
}

func TestValuesToInfo_NegativeAndFalse(t *testing.T) {
	v := typedValues()
	v["securelevel"] = "-1"
	v["children.max"] = "12"
	v["enforce_statfs"] = "0"
	v["devfs_ruleset"] = "0"
	v["persist"] = "false"
	info := param.ValuesToInfo(7, v)
	if info.SecureLevel != -1 || info.ChildrenMax != 12 || info.EnforceStatfs != 0 ||
		info.DevfsRuleset != 0 || info.Persist {
		t.Errorf("got securelevel=%d children.max=%d enforce_statfs=%d devfs_ruleset=%d persist=%v",
			info.SecureLevel, info.ChildrenMax, info.EnforceStatfs, info.DevfsRuleset, info.Persist)
	}
}

func TestValuesToInfo_Dying(t *testing.T) {
	for _, val := range []string{"true", "1"} {
		v := typedValues()
		v["dying"] = val
		if got := param.ValuesToInfo(7, v).State; got != types.StateDying {
			t.Errorf("dying=%q: State = %q, want %q", val, got, types.StateDying)
		}
	}
	for _, val := range []string{"false", "0", ""} {
		v := typedValues()
		v["dying"] = val
		if got := param.ValuesToInfo(7, v).State; got != types.StateActive {
			t.Errorf("dying=%q: State = %q, want %q", val, got, types.StateActive)
		}
	}
}

// Params keeps the v1.1.0 key set: the standard parameters only, not every
// allow.* the kernel knows.
func TestValuesToInfo_ParamsKeepsStandardKeys(t *testing.T) {
	info := param.ValuesToInfo(7, typedValues())
	std := map[string]bool{}
	for _, n := range param.StandardGetParams() {
		std[n] = true
	}
	for k := range info.Params {
		if !std[k] {
			t.Errorf("Params has non-standard key %q", k)
		}
	}
	if info.Params["allow.raw_sockets"] != "true" || info.Params["securelevel"] != "1" {
		t.Errorf("Params lost standard values: %v", info.Params)
	}
	if _, ok := info.Params["allow.suser"]; ok {
		t.Error("Params has allow.suser")
	}
}

func TestValuesToInfo_NoAllowValues(t *testing.T) {
	info := param.ValuesToInfo(7, map[string]string{"name": "x"})
	if info.Allow == nil || len(info.Allow) != 0 {
		t.Errorf("Allow = %#v, want empty non-nil map", info.Allow)
	}
}

func TestAllowParamName(t *testing.T) {
	tests := []struct {
		oid  string
		want string
		ok   bool
	}{
		{"security.jail.param.allow.raw_sockets", "allow.raw_sockets", true},
		{"security.jail.param.allow.mount.devfs", "allow.mount.devfs", true},
		{"security.jail.param.allow.mount.", "allow.mount", true},
		{"security.jail.param.allow.", "", false},
		{"security.jail.param.allowx", "", false},
		{"security.jail.param.securelevel", "", false},
		{"kern.ostype", "", false},
	}
	for _, tt := range tests {
		got, ok := param.AllowParamName(tt.oid)
		if got != tt.want || ok != tt.ok {
			t.Errorf("AllowParamName(%q) = %q, %v; want %q, %v", tt.oid, got, ok, tt.want, tt.ok)
		}
	}
}

func TestNormalizeAllowParams(t *testing.T) {
	in := []string{
		"security.jail.param.allow.set_hostname",
		"security.jail.param.allow.mount.",
		"security.jail.param.allow.mount.devfs",
		"security.jail.param.allow.raw_sockets",
		"security.jail.param.allow.mount.",
		"security.jail.param.enforce_statfs",
	}
	want := []string{"allow.mount", "allow.mount.devfs", "allow.raw_sockets", "allow.set_hostname"}
	if got := param.NormalizeAllowParams(in); !reflect.DeepEqual(got, want) {
		t.Errorf("NormalizeAllowParams = %v, want %v", got, want)
	}
}
