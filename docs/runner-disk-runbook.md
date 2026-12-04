# Self-hosted runner disk runbook (Windows + WSL2 + Docker Desktop)

How the C: drive filled up, what was changed, and how to keep it from happening again.

## Topology

- The CI runners (`runs-on: [self-hosted, linux]`) are **GitHub Actions runners inside WSL2 Ubuntu**:
  `/home/gh-runner/runner-1..4` (`laptop-wsl-1..4`), plus a Jenkins agent at `/home/jenkins-agent`.
- The runners build images and run integration tests against **Docker Desktop** (WSL2 backend).
- Both the Ubuntu distro and Docker store their data in **dynamic `.vhdx` files on `C:`**:
  - `%LOCALAPPDATA%\Packages\CanonicalGroupLimited.Ubuntu_79rhkp1fndgsc\LocalState\ext4.vhdx`
  - `%LOCALAPPDATA%\Docker\wsl\disk\docker_data.vhdx`

A dynamic VHDX **only grows**. Deleting files inside WSL/Docker frees blocks *inside* the virtual
disk but does **not** shrink the file on `C:`. This is why "freeing space" never moved the Windows
free-space number.

## Why C: filled (root causes)

1. **Go build cache grew to 81 GB.** `actions/setup-go` runs with `cache: false` (intentional — the
   persistent runner keeps `~/go` on disk), but nothing ever trimmed `/home/gh-runner/.cache/go-build`.
   This was the single largest consumer.
2. **Docker build cache reached 22 GB**, and repeated test runs left **93 exited `redis:7-alpine`
   containers + 132 anonymous volumes**. The test helpers (`backend/internal/testredis`,
   `backend/internal/testdb`) do register `t.Cleanup`, but a job cancel (`cancel-in-progress: true`)
   or a hard `go test -timeout 20m` kill skips cleanup, orphaning containers.
3. **VHDX files never shrink**, so all of the above stayed allocated on `C:` after pruning.
4. **`scripts/disk-guard.sh` cannot see the real disk.** Inside WSL, `df /` reports the 1007 GB
   virtual filesystem (~5% used), not the physical `C:`. So the guard never triggered even as `C:`
   hit 100%.
5. Personal data on the same drive: OneDrive (~52.7 GB), phone videos in `Downloads\NAYAN` (~16.5 GB),
   Claude-Data (~11.4 GB).

## What was done (this incident)

| Action | Effect |
|---|---|
| Cleared Windows/user Temp, CrashDumps, npm+pnpm caches | +7.45 GB |
| `docker container/image/builder/volume prune` (manual) | ~25 GB freed *inside* Docker |
| `scripts/prune-host.sh --apply` as `gh-runner` (`PRUNE_TOOL_CACHE_DAYS=0`) | WSL fs 13% → 5%; used 119 GB → 44 GB; go-build 81 GB → 22 GB |
| Enabled Docker Desktop **WSL integration** for `Ubuntu` (was disabled) | `docker` now works natively inside the runner |
| Installed `prune-host.sh` → `/usr/local/bin/mindforge-prune-host.sh` + **cron 04:10 daily** for `gh-runner` | recurring, bounded cleanup |
| Kept named volume `pg-perf-lab_pgdata` and all `mindforge/lab-*` images | no data loss |

Existing config reused as-is: `~/.docker/daemon.json` already caps BuildKit
(`builder.gc.defaultKeepStorage = 20GB`), and `Jenkinsfile` already calls `disk-guard.sh` before deploy.

## One remaining manual step (requires Administrator)

VHDX compaction needs admin and cannot be automated from the runner session. Run **once**:

> Double-click `Desktop\compact-wsl-disks.bat` and approve the UAC prompt.

It stops Docker Desktop + WSL, runs `diskpart` `compact vdisk` on both files, reports the new sizes,
and restarts Docker Desktop. Expect roughly **~140 GB** returned to `C:` (Docker disk is ~65 GB for
~9 GB of data; Ubuntu disk is ~136 GB for ~44 GB of data).

Canonical copy lives in `scripts/windows/` (`compact-wsl-disks.ps1` and its `.bat` launcher; the script writes the diskpart steps to `%TEMP%` from its own list of disks).

## Verification

```bash
wsl -d Ubuntu -e df -h /                       # guest usage (should be ~5%)
docker system df                               # docker data (should be small)
powershell -c "[math]::Round((Get-PSDrive C).Free/1GB,2)"   # host free space
```

## Prevention (ongoing)

- **In-guest cleanup (done):** cron runs `mindforge-prune-host.sh --apply` daily as `gh-runner`.
  It prunes Docker containers/images older than 72h, caps build cache, drops anonymous volumes, and
  trims Go/pip/bun/npm caches older than 14 days. It never touches lab images, verify caches, the Go
  toolchain, or named volumes.
- **Host compaction (recommended):** create a weekly elevated Scheduled Task running
  `scripts/windows/compact-wsl-disks.ps1` (needs admin to create). Without this, the VHDX will slowly
  grow again even though cron keeps the *content* small.
- **Docker Desktop WSL integration (done):** keep `Ubuntu` in Settings → Resources → WSL integration,
  otherwise `docker` inside the runner fails with "could not be found in this WSL 2 distro".
- **Move personal data off C::** set OneDrive to "Free up space" (cloud-only), move `Downloads\NAYAN`
  videos to external/cloud storage, relocate Claude-Data if possible.

## Troubleshooting

- **`wsl` fails with `E_FAIL` / `CreateInstance`:** usually the host is too full to allocate the 8 GB
  swap from `.wslconfig`. Free space (compact a VHDX) and retry.
- **`docker: could not be found in this WSL 2 distro`:** WSL integration is off, or the distro was
  already running when Docker Desktop started. Enable integration in Docker Desktop and
  `wsl --terminate Ubuntu`.
- **`WSLInterop` missing (Windows `.exe` won't run in WSL, "Exec format error"):**
  `echo ':WSLInterop:M::MZ::/init:PF' > /proc/sys/fs/binfmt_misc/register` (root). If it recurs on
  boot with `systemd=true`, add a small systemd unit that re-registers it after `systemd-binfmt`.
- **`prune-host.sh` warns `--keep-storage is deprecated`:** Docker 29 renamed it to
  `--reserved-space`. Harmless today; update the flag (with an older-Docker fallback) when convenient.
