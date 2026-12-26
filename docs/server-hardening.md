# Server hardening: network rules, encrypted data stores, separate database users

Three protections for the cluster. Each is a chart setting or a script, each is tried on [staging](staging.md) first, and each
can be undone.

| Protection | What it stops | Where |
|---|---|---|
| Closed network | another app on the same cluster reaching our pods | `networkPolicy.defaultDeny` in the chart |
| Encrypted data stores | reading passwords or data off the pod network | `datastoreTLS` in the chart, `scripts/harden-datastores.sh <env> tls` |
| Separate database users | a bug in the app dropping tables, reading other databases or running commands as the database superuser | `scripts/harden-datastores.sh <env> users` |

## Turn them on

Order matters. The Secret is not part of the Helm release, so if a deploy that changes both fails and rolls back, the old
release would read the new Secret. Doing one thing per deploy avoids that: at every step the previous release still works.

Each deploy below is `bash scripts/deploy-by-hand.sh`, which takes a backup and runs the staging check first.

1. In `k8s/chart/mindforge/values-ideapad.yaml` set `datastoreTLS.enabled: true` (keep `plaintext: true`) and
   `networkPolicy.defaultDeny.enabled: true`. Merge, deploy. Both stores now answer encrypted and plain connections.
2. On the ideapad, in the deploy checkout:
   ```bash
   bash scripts/harden-datastores.sh ideapad users
   bash scripts/harden-datastores.sh ideapad tls
   ```
   They only rewrite `k8s/secrets.ideapad.env` (the old file is kept beside it) and create the two database users. Deploy.
3. Set `datastoreTLS.plaintext: false`. Merge, deploy. Plain connections are now refused.

## Check that they work

```bash
kubectl -n mindforge exec -i postgres-0 -- sh -c 'psql -U $POSTGRES_USER -d mindforge' <<'SQL'
SELECT a.usename, s.ssl, count(*) FROM pg_stat_ssl s JOIN pg_stat_activity a USING (pid)
WHERE a.client_addr IS NOT NULL GROUP BY 1, 2;
SQL
```
Expect only `mindforge_app` and `labproxy`, both with `ssl = t`.

## Who may do what

| User | Used by | Rights |
|---|---|---|
| `mindforge` (owner) | the migration step of a deploy, backups | everything |
| `mindforge_app` | the running backend | read and write rows; cannot change the schema or the list of migrations |
| `labproxy` | the lab relay | reads four lab tables, updates one timestamp |

A new table is covered by itself: the owner's default privileges give `mindforge_app` its rights. A migration that must hide a
table from the app revokes them in the same file. For this user the database also hides other organizations' rows on some
tables: [tenant-row-security.md](tenant-row-security.md). `mindforge_app` cannot run migrations, so the deploy's migration step uses
`MIGRATE_DATABASE_URL`; the kit lets the app start when nothing is pending.

## Undo

| Step | How |
|---|---|
| 3 | `datastoreTLS.plaintext: true`, deploy |
| 2 | copy `k8s/secrets.ideapad.before-users-<time>.env` back over `k8s/secrets.ideapad.env`, deploy. The two users can stay |
| 1 | only after 2 is undone: set the two values back to `false`, deploy |

## Change a password

`mindforge_app` or `labproxy`: put the owner's URL back in `DATABASE_URL` (or `LABPROXY_DB_URL`), run the `users` step again (it
makes a new password for a user whose URL is not in the file), deploy straight after. Between the two the running app keeps its
open connections but cannot open new ones, so do it at a quiet time.

## Details worth knowing

- The certificates come from a private authority that cert-manager creates in the namespace, valid for ten years. Postgres and
  Redis read them at start, so after replacing one restart both.
- The Go services trust it through `SSL_CERT_DIR`, which is added to the system's own list. Nothing in the code knows about it.
- Inside the Postgres pod `127.0.0.1` needs no password, as in the official image. That covers backups and
  `kubectl port-forward`, and whoever can do those already controls the cluster.
- Files in `k8s/` whose name matches `secrets.*.env` are never committed.

## What each pod may do

Every container the chart starts has CPU and memory limits. The rest:

| Pod | Runs as | Rights | Cluster token |
|---|---|---|---|
| backend, its migration step | non-root, read-only files | none | yes: it starts lab pods |
| frontend | non-root (1001) | none | no |
| labproxy | non-root (10001), read-only files | none | no |
| postgres, redis | start as root, fix the owner of the data folder, then switch to their own user | the five needed for that step; the server itself has none | no |
| piston | see [labs.md](labs.md), "Piston sandbox" | none on the host (sysbox); host root in the chart default | no |
| piston's language installer | non-root, read-only files | none | no |
| object store | root | the container defaults | yes |

"None" means all capabilities dropped, no way to gain rights, and the runtime's default system-call filter. Redis used to run
as root because the chart skipped the image's own start script; its files change owner by themselves on the next start, and an
older release can still read them.

Still open, because each needs a test first:

- **Frontend with read-only files.** Next.js writes `.next/cache` and temporary files, so it needs writable folders there.
- **Frontend gets the whole Secret**, including the database address and signing keys. It should get only the keys it reads, as
  labproxy does.
- **Postgres without the root start.** Works for an existing database. A new volume belongs to root, and Postgres refuses it.
- **Object store:** same settings as Postgres, once its replacement is in.

Check on staging: `bash scripts/staging.sh up`, `bash scripts/staging.sh test`, then
`kubectl -n mindforge-stage exec deploy/redis -- stat -c %U /proc/1` must print `redis`, and the same for `postgres-0` `postgres`.
