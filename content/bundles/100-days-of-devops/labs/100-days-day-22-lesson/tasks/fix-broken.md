`/home/labuser/work/day-22/broken/Dockerfile` is full of habits that hurt (and it does not even build here: there is no `python:latest` in this offline lab). Run `hadolint broken/Dockerfile` and fix the file in place, keeping what it does: a Python base (`python:3.12-alpine` is the one available), the file `/srv/BUILD`, `app.py` at `/srv/app.py`, `/srv` as the working directory, started by `python3 /srv/app.py`.

Two more demands: the container must not run as root (create a user with `adduser -D app` and switch to it), and `hadolint --failure-threshold info broken/Dockerfile` must pass without any `hadolint ignore` comment.

The check builds the image, runs it with a message it picks itself in the `MESSAGE` environment variable, and looks inside the running container.
