# Changelog

All notable changes to this project are documented here. The format is based
on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.2.0] - 2026-12-11

### Added

- `jail.ListAll` returns active and dying jails (`jail_get(2)` with
  `JAIL_DYING`, like `jls -d`); `Info.State` is `StateActive` or
  `StateDying`. `List`, `Get` and `Exists` still return active jails only.
- `Info` gains typed fields, filled by `Get`, `List` and `ListAll`:
  `Allow map[string]bool` (every `allow.*` parameter the running kernel
  exports, keyed without the `allow.` prefix, e.g. `raw_sockets`,
  `mount.devfs`), `SecureLevel`, `ChildrenMax`, `EnforceStatfs`,
  `DevfsRuleset` and `Persist`. `Info.Params` keeps its previous keys.
  `Get`, `List`, `ListAll` and `Exists` now also read every `allow.*`
  parameter, one walk of the sysctl tree per call.
- `jail.AllowParams` returns the sorted names of the `allow.*` parameters
  the kernel exports, read by walking the sysctl tree under
  `security.jail.param.allow` (no `sysctl(8)`).
- `jail.Processes` returns the pids of the processes in a jail, read from
  `kern.proc.proc` with `struct kinfo_proc` from `<sys/user.h>`. Zombies are
  included. Only processes the caller may see are listed
  (`security.bsd.see_other_uids`, `security.bsd.see_jail_proc`); root on
  the host sees all. A jid of 0 (the host) or less is rejected with
  `ErrInvalidArgument`.

### Changed

- Requires go-freebsd-ifc v1.4.1 (was v1.1.0).

### Fixed

- `vnet.Setup` could fail with "bridge add member: ... resource not found"
  depending on earlier C heap use: go-freebsd-ifc before v1.2.0 left the
  bridge ioctl request unzeroed, so stale bytes followed the bridge name.
  Fixed by requiring go-freebsd-ifc v1.4.1.
- `Get`, `List` and `Exists` reported an unknown parameter in `jail_get(2)`
  (for example an `allow.mount.<fs>` whose module was unloaded) as
  `ErrNotFound`, i.e. as a missing jail or the end of the list; it is now
  `ErrInvalidArgument`. Errors from the sysctl walks never match
  `ErrNotFound`.
- `Info.State` was never `StateDying`: the `dying` parameter is exported as
  `true`/`false`, not `1`/`0`.

## [1.1.0] - 2026-11-08

### Changed

- **Breaking (API):** `vnet.Setup` and `vnet.Teardown` take a `*vnet.NetworkConfig`.
  Released as a minor version because `vnet.Setup` never worked in 1.0.0 (the
  kernel rejected `vnet.interface`); update calls to `vnet.Setup(&cfg)`.
  `Setup` fills in the names of the interfaces it created (`EpairHost`,
  `EpairJail`, `Bridge`) so the same value can be passed to `Teardown`;
  previously the names were lost and `Teardown` could not remove them.
- Requires go-freebsd-ifc v1.1.0 or later (`MoveToVNET`).

### Added

- `vnet.Setup` assigns `HostAddress` to the bridge (the field was documented
  but ignored) and rolls back the epair and bridge it created when a later
  step fails.
- `MountDevFS` mounts devfs on `<Path>/dev` with `nmount(2)` before the jail is
  created, applying `DevFSRuleset` (default 4, `devfsrules_jail`), like
  jail(8)'s `mount.devfs`. `Remove` unmounts it once no other jail uses the
  path. Like jail(8), the mount point must be a real directory inside the
  jail root: a `dev` symlink (which the jail itself could plant to get a devfs
  mounted over a host directory) and paths resolving to `/` are refused.
- `Create` and `CreateOrUpdate` roll back (remove the jail, unmount devfs)
  when moving an interface or mounting devfs fails.
- E2E tests for VNET jails, `vnet.Setup`/`Teardown` and devfs.
- GitHub Actions CI: gofmt, `go mod tidy`, Linux build and unit tests, and the
  full e2e suite as root in FreeBSD 14.5 and 15.1 VMs under QEMU.
- Community files: contributing guide, code of conduct, security policy,
  changelog, issue and PR templates, Dependabot configuration.

### Fixed

- `VNETInterface` always failed with "unknown parameter: vnet.interface":
  it is a jail(8) pseudo-parameter, not a kernel one. Interfaces are now moved
  with `SIOCSIFVNET` after the jail is created.
- `MountDevFS` always failed with "unknown parameter: mount.devfs" (same cause).
- An unknown jail parameter was reported as `ErrNotFound` ("jail not found");
  it is now `ErrInvalidArgument`.
- `CreateOrUpdate` on an existing VNET jail failed with "vnet cannot be
  changed after creation"; `vnet`, like `path`, is no longer sent on update.
- `vnet.Setup` failed with "create epair: invalid argument" when `if_epair`
  was not loaded (fixed in go-freebsd-ifc, which now loads it).
- `go build ./...` failed on non-FreeBSD systems because `internal/c/jail_wrap.c`
  had no build constraint.

## [1.0.0] - 2026-04-26

### Added

- Initial release: create, update, remove, get and list jails through libjail;
  command execution with `jexec`; VNET helpers; `jail.conf` rendering and
  parsing; typed errors; `ErrNotSupported` stubs on non-FreeBSD systems.

[Unreleased]: https://github.com/zombocoder/go-freebsd-jail/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/zombocoder/go-freebsd-jail/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/zombocoder/go-freebsd-jail/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/zombocoder/go-freebsd-jail/releases/tag/v1.0.0
