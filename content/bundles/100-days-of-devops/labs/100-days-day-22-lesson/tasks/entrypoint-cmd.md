In `/home/labuser/work/day-22/cli` there is a script `run.sh`. Write `/home/labuser/work/day-22/cli/Dockerfile` (base `alpine:3.20`) so that the container behaves like a command: `run.sh` is copied to `/usr/local/bin/run.sh`, the **entrypoint** is that script, and the **default arguments** are `--port 8080`, so that running the image with other arguments replaces only the port.

Both instructions must be in exec form. Try it with `docker build -t day22-cli cli`, `docker run --rm day22-cli` and `docker run --rm day22-cli --port 9000`.
