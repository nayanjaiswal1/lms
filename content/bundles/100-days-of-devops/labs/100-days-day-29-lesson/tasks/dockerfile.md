In `/home/labuser/work/day-29/harden` write the `Dockerfile` for the app (`app.py`, a small web server on port 8080) with these properties:

- the final `FROM` is the **approved base pinned by digest**: image and digest are in `base-images.lock`
- a dedicated user is created in the image and the image ends with `USER` and a **numeric** id of 1000 or more
- a `HEALTHCHECK` that really asks the app (busybox `wget` is in the base), `COPY` (not `ADD`), exec-form `CMD`, no secret in `ENV` or `ARG`
- the secret file `.env` in the folder must not be sent to the builder (write `.dockerignore`)

`hadolint` must report nothing at warning level, and `docker build -t hardened .` must produce an image whose container answers on 8080 as that user and reports `healthy`. The offline lab cannot `pip install`, so the app uses only the standard library.
