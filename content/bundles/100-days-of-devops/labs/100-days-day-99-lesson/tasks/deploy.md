Yesterday's pipeline produced artifacts; `artifacts/` holds `app-1.0.0.tar.gz`, `app-1.1.0.tar.gz` and the broken `app-2.0.0-broken.tar.gz`. Write `/home/labuser/work/day-99/deploy.sh` (executable). Usage: `./deploy.sh ARTIFACT.tar.gz`, run from the script's directory; the port comes from `$PORT` (default: the value in `app.env`, 18990).

1. Unpack the artifact into `releases/<version>/` (the version is the content of the `VERSION` file **inside** the artifact). Never overwrite a different version, and keep old releases.
2. Stop the running service (its pid is in `run/app.pid`), point the symlink `current` at the new release **atomically**, and start `python3 main.py` from `current` in the background with its output appended to `logs/app.log` and its pid written to `run/app.pid`.
3. Wait (at most `$HEALTH_TIMEOUT` seconds, default 5) until `/healthz` answers 200 **and** `/version` returns the new version. Print `deployed <version>` and exit 0, or print an error and exit 1.
