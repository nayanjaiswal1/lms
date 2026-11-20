`/home/labuser/work/day-23/svc/Dockerfile` "compiles" a service with `python compile.py /out` (a stand-in for `go build` or `cargo build`: it bakes `message.txt` into the executable `/out/app`) and ships the whole 49 MB Python image, toolchain and source included. Rewrite it as a multi-stage Dockerfile:

- a named build stage (`AS builder`) from `python:3.12-alpine` that runs the compile step
- a small final stage from `alpine:3.20` that only gets the compiled executable with `COPY --from=builder`
- no Python and no source in the final image, and `CMD` or `ENTRYPOINT` in exec form

Test it with `docker build -t day23-svc svc`, `docker run -d -p 8080:8080 day23-svc` and `curl localhost:8080`; compare `docker images`. `hadolint` must pass at warning level. The check builds your Dockerfile with a message of its own, so a service that was not really compiled in the build cannot pass.
