# Staging: try a release before the live site gets it

`scripts/staging.sh` puts a throwaway copy of the app next to the live one on the ideapad, in its own namespaces
(`mindforge-stage`, `mindforge-stage-labs`), checks it, and deletes it. It uses the same images and the same Helm chart as
the live site. `scripts/deploy-by-hand.sh` runs it before every deploy, so a release that fails never reaches learners.

What the copy does **not** share with the live site: database, files, secrets (made up on the spot), addresses. It holds only
the demo accounts, sends no email, and cannot be opened from the internet.

## Use it

Run on the ideapad, in a checkout whose images are already in k3s (`scripts/build-k3s-local-images.sh` or a hand deploy).

| Command | What it does | Time |
|---|---|---|
| `bash scripts/staging.sh check` | up, strict, up, test, down | about 5 min |
| `bash scripts/staging.sh strict` | give the copy the live site's limited database users and encrypted connections; `up` again applies it | 10 s |
| `bash scripts/staging.sh up` | start the copy and leave it running | 2-3 min |
| `bash scripts/staging.sh test` | pages, sign-in, taking a test, starting a code lab, isolation of the databases | 1-2 min |
| `bash scripts/staging.sh load` | one minute of steady visitors, then what the CPU limits did | 1-2 min |
| `bash scripts/staging.sh down` | delete the copy, its data and its secrets file | 1 min |

Test a chart setting before turning it on for the live site by adding Helm arguments:
`bash scripts/staging.sh up --set networkPolicy.defaultDeny.enabled=true`.

Open the copy in a browser from another machine on the same network by adding `<ideapad address> stage.sadhaklab.in` to that
machine's hosts file, then `http://stage.sadhaklab.in`. The demo accounts are in `backend/db/fixtures/dev_seed.sql`.

## Reading a failure

- `FAIL: / answered 504`: the pods run but are not reachable. `kubectl -n mindforge-stage get pods`, then `logs deploy/backend`.
- `FAIL: from another namespace, want only the cluster API reachable`: a network rule is missing; do not deploy that chart.
- `FAIL: the API smoke run missed its limits`: k6 prints which one. Limits: [qa/load-and-accessibility.md](qa/load-and-accessibility.md).
- A pod stays `Pending` with `Insufficient cpu`: the copy reserves about one of the four cores until `down`. Lab starts on the live
  site compete for the same room, so do not leave a copy running.
- `only Nm of CPU is free to reserve`: `scripts/cpu-room.sh` stopped the copy, or the live deploy, before it changed anything. On a
  full node Postgres could not start again after its restart. Wait for running labs to end.
- `only N MB of memory is free`: stop running labs or a build first. The check protects the live site.

## What it cannot tell you

- It starts from an empty database, so it does not rehearse a migration against real rows. The weekly restore drill does
  ([backup-dr.md](backup-dr.md)), and `helm upgrade --atomic` rolls back a migration that fails.
- The frontend image is built for `sadhaklab.in`, so absolute links in the copy point at the live site.
- No Piston by default: running snippets is not tested. A second privileged container would share the host's process groups with
  the live one. Under sysbox it can run here: [labs.md](labs.md), "Piston sandbox".
- Labs that need a sandbox are not started; `scripts/e2e-dev-lab.sh` does that.
