---
kind: lesson
stable_key: 100-days/revision-6/lesson
course: 100-days-of-devops
section: revision-6
section_title: 'Revision & Test 6: days 26 to 30'
section_position: 36
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Revision 6: Compose, config, hardening and troubleshooting (days 26 to 30)'
estimated_minutes: 15
source:
  - original
---

The second half of the Docker block: describing a whole application as a Compose file, giving it configuration, secrets and health, locking it down, and finding what is wrong when it does not load. Skim the recap, redo any lab you found slow, then take the test.

## Day 26: Compose services

- A compose file lists services (`image` or `build`), published `ports` (host:container), `depends_on` and `restart`. Publish only the entry point. Pin image tags.
- Profiles keep optional services off by default. With several `-f` files: scalars are replaced, maps merge, lists append; `!override` replaces a list. `docker compose config` renders the merged result (add `--format json` to script against it).

## Day 27: Volumes and networks

- State needs a mount: a named volume for databases, a bind mount (`:ro`) for host files, tmpfs for scratch. `down` keeps named volumes, `down -v` removes them.
- Services reach only services that share a network. `internal: true` removes outside access. Anchors with `x-` keys and `<<: *name` keep files DRY; compare `config` before and after.

## Day 28: Config, secrets and health

- `${VAR:-default}` supplies a default, `${VAR:?message}` makes a missing value an error. Precedence: shell, then `.env`, then the default.
- Secrets are files under `/run/secrets`; use `*_FILE` variables and keep the password out of `environment`. A healthcheck (`test`, `interval`, `timeout`, `retries`, `start_period`) plus `condition: service_healthy` orders startup by readiness.

## Day 29: Hardening

- Audit an image: `User` empty means root; look for secrets in `Env` and for `.env`/keys in layers. A later `rm` does not remove a file from its layer.
- Harden: digest-pinned base from an approved list, numeric non-root `USER`, `HEALTHCHECK`, `COPY`, no secrets in `ENV`/`ARG`. At run time: `cap_drop: [ALL]`, `read_only`, `no-new-privileges`, limits, never `privileged` or the Docker socket.

## Day 30: Troubleshooting

- Dockerfile: walk the instructions in order and track which files exist (context paths, `WORKDIR`, copy before use). Compose: `config`, read the first error, fix, repeat; check duplicate ports and undeclared volumes or networks.
- Registry: list what exists (`curl localhost:5000/v2/<name>/tags/list`), compare versions with `sort -V`, resolve digests; `latest` is only a label.
