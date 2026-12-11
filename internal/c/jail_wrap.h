#ifndef GJ_JAIL_WRAP_H
#define GJ_JAIL_WRAP_H

#include <sys/types.h>

struct gj_param {
	const char *name;
	const char *value;
	int is_bool;
};

struct gj_result {
	int jid;
	int errnum;
	char errmsg[1024];
};

/*
 * gj_jail_set creates or updates a jail using jailparam_set.
 * flags: JAIL_CREATE (0x01), JAIL_UPDATE (0x02), or both (0x03).
 */
struct gj_result gj_jail_set(struct gj_param *params, int nparams, int flags);

/*
 * gj_jail_get retrieves jail parameters.
 * The first parameter should be the lookup key (name or jid with a value).
 * Remaining parameters are names to fetch (values filled in by export).
 * Returns jid on success, -1 on error.
 */
struct gj_result gj_jail_get(struct gj_param *params, int nparams, int flags);

/*
 * gj_jail_get_export exports a single parameter value after a successful gj_jail_get.
 * Caller must free the returned string with gj_free.
 * Returns NULL on error.
 */
char *gj_jail_get_export(const char *jid_str, const char *param_name);

/*
 * gj_jail_remove removes a jail by JID.
 * Returns result with jid=0 on success.
 */
struct gj_result gj_jail_remove(int jid);

/*
 * gj_jail_attach attaches the calling process to a jail.
 * Returns result with jid=0 on success.
 */
struct gj_result gj_jail_attach(int jid);

/*
 * gj_mount_devfs mounts a devfs instance on fspath and applies ruleset
 * (equivalent of "mount -t devfs -o ruleset=N devfs fspath").
 * Returns result with jid=0 on success.
 */
struct gj_result gj_mount_devfs(const char *fspath, int ruleset);

/*
 * gj_unmount unmounts the file system mounted on path.
 * Returns result with jid=0 on success.
 */
struct gj_result gj_unmount(const char *path, int force);

/*
 * gj_allow_oids walks the sysctl MIB tree under security.jail.param.allow
 * (sysctl {0,2} "next" and {0,1} "name") and returns the full OID names of
 * its non-node entries in *names, NUL-separated, *len bytes in total.
 * Caller frees *names with gj_free.
 */
struct gj_result gj_allow_oids(char **names, size_t *len);

/*
 * gj_jail_pids returns, in *pids (*npids entries), the pids of every
 * process whose ki_jid is jid (sysctl kern.proc.proc, zombies included).
 * Caller frees *pids with gj_free.
 */
struct gj_result gj_jail_pids(int jid, int **pids, int *npids);

void gj_free(void *ptr);

#endif /* GJ_JAIL_WRAP_H */
