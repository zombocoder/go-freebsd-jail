//go:build freebsd

/*
 * The build constraint above keeps this file out of non-FreeBSD builds,
 * where the cgo bindings in cgo.go are excluded as well.
 */

#include "jail_wrap.h"

#include <sys/param.h>
#include <sys/jail.h>
#include <sys/mount.h>
#include <sys/sysctl.h>
#include <sys/uio.h>
#include <sys/user.h>
#include <errno.h>
#include <stdio.h>
#include <jail.h>
#include <stdlib.h>
#include <string.h>

/* jail_errmsg is a global in libjail — not thread-safe.
 * The Go layer must serialize calls with a mutex. */
extern char jail_errmsg[];

static void result_ok(struct gj_result *res, int jid)
{
	res->jid = jid;
	res->errnum = 0;
	res->errmsg[0] = '\0';
}

static void result_err(struct gj_result *res)
{
	res->jid = -1;
	res->errnum = errno;
	if (jail_errmsg[0] != '\0') {
		strlcpy(res->errmsg, jail_errmsg, sizeof(res->errmsg));
		jail_errmsg[0] = '\0';
	} else {
		strlcpy(res->errmsg, strerror(errno), sizeof(res->errmsg));
	}
}

struct gj_result
gj_jail_set(struct gj_param *params, int nparams, int flags)
{
	struct gj_result res;
	struct jailparam *jp;
	int i, jid;

	jp = calloc(nparams, sizeof(struct jailparam));
	if (jp == NULL) {
		res.jid = -1;
		res.errnum = ENOMEM;
		strlcpy(res.errmsg, "calloc failed", sizeof(res.errmsg));
		return res;
	}

	for (i = 0; i < nparams; i++) {
		if (jailparam_init(&jp[i], params[i].name) != 0) {
			/* libjail reports an unknown parameter as ENOENT, which would
			 * otherwise surface as "jail not found". */
			if (errno == ENOENT)
				errno = EINVAL;
			result_err(&res);
			jailparam_free(jp, i);
			free(jp);
			return res;
		}
		if (!params[i].is_bool && params[i].value != NULL) {
			if (jailparam_import(&jp[i], params[i].value) != 0) {
				result_err(&res);
				jailparam_free(jp, i + 1);
				free(jp);
				return res;
			}
		}
	}

	jid = jailparam_set(jp, nparams, flags);
	if (jid < 0) {
		result_err(&res);
	} else {
		result_ok(&res, jid);
	}

	jailparam_free(jp, nparams);
	free(jp);
	return res;
}

struct gj_result
gj_jail_get(struct gj_param *params, int nparams, int flags)
{
	struct gj_result res;
	struct jailparam *jp;
	int i, jid;

	jp = calloc(nparams, sizeof(struct jailparam));
	if (jp == NULL) {
		res.jid = -1;
		res.errnum = ENOMEM;
		strlcpy(res.errmsg, "calloc failed", sizeof(res.errmsg));
		return res;
	}

	for (i = 0; i < nparams; i++) {
		if (jailparam_init(&jp[i], params[i].name) != 0) {
			/* An unknown parameter is not "jail not found" (nor the
			 * end of a lastjid walk). */
			if (errno == ENOENT)
				errno = EINVAL;
			result_err(&res);
			jailparam_free(jp, i);
			free(jp);
			return res;
		}
		if (params[i].value != NULL && params[i].value[0] != '\0') {
			if (jailparam_import(&jp[i], params[i].value) != 0) {
				result_err(&res);
				jailparam_free(jp, i + 1);
				free(jp);
				return res;
			}
		}
	}

	jid = jailparam_get(jp, nparams, flags);
	if (jid < 0) {
		result_err(&res);
		jailparam_free(jp, nparams);
		free(jp);
		return res;
	}

	result_ok(&res, jid);

	/* Export values back into params */
	for (i = 0; i < nparams; i++) {
		char *val = jailparam_export(&jp[i]);
		if (val != NULL) {
			/* Caller is responsible for freeing via gj_free */
			params[i].value = val;
		}
	}

	jailparam_free(jp, nparams);
	free(jp);
	return res;
}

char *
gj_jail_get_export(const char *jid_str, const char *param_name)
{
	struct jailparam jp[2];
	int jid;
	char *val;

	if (jailparam_init(&jp[0], "jid") != 0)
		return NULL;
	if (jailparam_import(&jp[0], jid_str) != 0) {
		jailparam_free(jp, 1);
		return NULL;
	}
	if (jailparam_init(&jp[1], param_name) != 0) {
		jailparam_free(jp, 1);
		return NULL;
	}

	jid = jailparam_get(jp, 2, 0);
	if (jid < 0) {
		jailparam_free(jp, 2);
		return NULL;
	}

	val = jailparam_export(&jp[1]);
	jailparam_free(jp, 2);
	return val; /* caller frees with gj_free */
}

struct gj_result
gj_jail_remove(int jid)
{
	struct gj_result res;
	if (jail_remove(jid) < 0) {
		result_err(&res);
	} else {
		result_ok(&res, 0);
	}
	return res;
}

struct gj_result
gj_jail_attach(int jid)
{
	struct gj_result res;
	if (jail_attach(jid) < 0) {
		result_err(&res);
	} else {
		result_ok(&res, 0);
	}
	return res;
}

void
gj_free(void *ptr)
{
	free(ptr);
}

static void
iov_set(struct iovec *iov, const char *name, const char *val)
{
	iov[0].iov_base = __DECONST(char *, name);
	iov[0].iov_len = strlen(name) + 1;
	iov[1].iov_base = __DECONST(char *, val);
	iov[1].iov_len = val == NULL ? 0 : strlen(val) + 1;
}

struct gj_result
gj_mount_devfs(const char *fspath, int ruleset)
{
	struct gj_result res;
	struct iovec iov[10];
	char rs[16], errmsg[256];

	snprintf(rs, sizeof(rs), "%d", ruleset);
	errmsg[0] = '\0';

	iov_set(&iov[0], "fstype", "devfs");
	iov_set(&iov[2], "fspath", fspath);
	iov_set(&iov[4], "from", "devfs");
	iov_set(&iov[6], "ruleset", rs);
	iov[8].iov_base = __DECONST(char *, "errmsg");
	iov[8].iov_len = sizeof("errmsg");
	iov[9].iov_base = errmsg;
	iov[9].iov_len = sizeof(errmsg);

	if (nmount(iov, 10, 0) != 0) {
		res.jid = -1;
		res.errnum = errno;
		strlcpy(res.errmsg, errmsg[0] != '\0' ? errmsg : strerror(errno),
		    sizeof(res.errmsg));
		return res;
	}
	result_ok(&res, 0);
	return res;
}

struct gj_result
gj_unmount(const char *path, int force)
{
	struct gj_result res;

	if (unmount(path, force ? MNT_FORCE : 0) != 0) {
		res.jid = -1;
		res.errnum = errno;
		strlcpy(res.errmsg, strerror(errno), sizeof(res.errmsg));
		return res;
	}
	result_ok(&res, 0);
	return res;
}

static void
result_errno(struct gj_result *res, int errnum, const char *what)
{
	res->jid = -1;
	res->errnum = errnum;
	snprintf(res->errmsg, sizeof(res->errmsg), "%s: %s", what,
	    strerror(errnum));
}

#define GJ_ALLOW_NODE "security.jail.param.allow"

struct gj_result
gj_allow_oids(char **names, size_t *len)
{
	struct gj_result res;
	int base[CTL_MAXNAME], qoid[CTL_MAXNAME + 2], next[CTL_MAXNAME];
	size_t baselen, nextlen, namelen, cap, used;
	u_int kind;
	char name[1024], fmt[1024], *buf, *nbuf;

	*names = NULL;
	*len = 0;

	baselen = CTL_MAXNAME;
	if (sysctlnametomib(GJ_ALLOW_NODE, base, &baselen) != 0) {
		result_errno(&res, errno, "sysctlnametomib(" GJ_ALLOW_NODE ")");
		return res;
	}

	cap = 1024;
	used = 0;
	buf = malloc(cap);
	if (buf == NULL) {
		result_errno(&res, ENOMEM, "malloc");
		return res;
	}

	/* Start the "next" walk at the allow node itself. */
	memcpy(next, base, baselen * sizeof(int));
	nextlen = baselen;
	for (;;) {
		qoid[0] = CTL_SYSCTL;
		qoid[1] = CTL_SYSCTL_NEXT;
		memcpy(qoid + 2, next, nextlen * sizeof(int));
		namelen = sizeof(next);
		if (sysctl(qoid, nextlen + 2, next, &namelen, NULL, 0) != 0) {
			if (errno == ENOENT)
				break; /* end of the tree */
			result_errno(&res, errno, "sysctl(0.2)");
			free(buf);
			return res;
		}
		nextlen = namelen / sizeof(int);

		/* Left the allow subtree? */
		if (nextlen <= baselen ||
		    memcmp(next, base, baselen * sizeof(int)) != 0)
			break;

		/* Skip nodes; only leaves are parameters. */
		qoid[1] = CTL_SYSCTL_OIDFMT;
		memcpy(qoid + 2, next, nextlen * sizeof(int));
		namelen = sizeof(fmt);
		if (sysctl(qoid, nextlen + 2, fmt, &namelen, NULL, 0) != 0) {
			if (errno == ENOENT)
				continue; /* vanished since "next"; walk on */
			result_errno(&res, errno, "sysctl(0.4)");
			free(buf);
			return res;
		}
		memcpy(&kind, fmt, sizeof(kind));
		if ((kind & CTLTYPE) == CTLTYPE_NODE)
			continue;

		qoid[1] = CTL_SYSCTL_NAME;
		namelen = sizeof(name);
		if (sysctl(qoid, nextlen + 2, name, &namelen, NULL, 0) != 0) {
			if (errno == ENOENT)
				continue; /* vanished since "next"; walk on */
			result_errno(&res, errno, "sysctl(0.1)");
			free(buf);
			return res;
		}
		name[sizeof(name) - 1] = '\0';
		namelen = strlen(name) + 1;
		if (used + namelen > cap) {
			cap = (used + namelen) * 2;
			nbuf = realloc(buf, cap);
			if (nbuf == NULL) {
				result_errno(&res, ENOMEM, "realloc");
				free(buf);
				return res;
			}
			buf = nbuf;
		}
		memcpy(buf + used, name, namelen);
		used += namelen;
	}

	*names = buf;
	*len = used;
	result_ok(&res, 0);
	return res;
}

struct gj_result
gj_jail_pids(int jid, int **pids, int *npids)
{
	struct gj_result res;
	struct kinfo_proc *kp, *nkp;
	int mib[3] = { CTL_KERN, KERN_PROC, KERN_PROC_PROC };
	size_t len, n, i;
	int *out, tries, count;

	*pids = NULL;
	*npids = 0;
	kp = NULL;

	for (tries = 0;; tries++) {
		if (sysctl(mib, 3, NULL, &len, NULL, 0) != 0) {
			result_errno(&res, errno, "sysctl(kern.proc.proc)");
			free(kp);
			return res;
		}
		len += len / 4 + sizeof(struct kinfo_proc); /* room to grow */
		nkp = realloc(kp, len);
		if (nkp == NULL) {
			result_errno(&res, ENOMEM, "realloc");
			free(kp);
			return res;
		}
		kp = nkp;
		if (sysctl(mib, 3, kp, &len, NULL, 0) == 0)
			break;
		if (errno != ENOMEM || tries >= 8) {
			result_errno(&res, errno, "sysctl(kern.proc.proc)");
			free(kp);
			return res;
		}
	}

	if (len % sizeof(struct kinfo_proc) != 0 ||
	    (len > 0 && kp[0].ki_structsize != (int)sizeof(struct kinfo_proc))) {
		res.jid = -1;
		res.errnum = EINVAL;
		snprintf(res.errmsg, sizeof(res.errmsg),
		    "kern.proc.proc: kinfo_proc size mismatch "
		    "(kernel %d, userland %zu)",
		    len > 0 ? kp[0].ki_structsize : 0,
		    sizeof(struct kinfo_proc));
		free(kp);
		return res;
	}
	n = len / sizeof(struct kinfo_proc);

	out = malloc((n > 0 ? n : 1) * sizeof(int));
	if (out == NULL) {
		result_errno(&res, ENOMEM, "malloc");
		free(kp);
		return res;
	}
	count = 0;
	for (i = 0; i < n; i++) {
		if (kp[i].ki_jid == jid)
			out[count++] = kp[i].ki_pid;
	}
	free(kp);

	*pids = out;
	*npids = count;
	result_ok(&res, 0);
	return res;
}
