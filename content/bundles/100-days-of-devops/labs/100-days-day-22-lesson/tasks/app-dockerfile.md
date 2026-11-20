In `/home/labuser/work/day-22/app` there is a small Python web app (`app.py`, `message.txt`, `requirements.txt`). Write `/home/labuser/work/day-22/app/Dockerfile` for it:

- start from `python:3.12-alpine` (an explicit tag, never `latest`; there is no internet, so this is the Python image available here)
- an absolute `WORKDIR`
- copy `requirements.txt` first, install with `pip install -r requirements.txt`, and only then copy the rest of the source
- document port 8080 with `EXPOSE`
- start the app with a `CMD` in exec form

Check it with `docker build -t day22-app app` and `docker run -d -p 8080:8080 day22-app`, then `curl localhost:8080`. `hadolint` must report nothing at warning level. The check builds your Dockerfile itself, runs the app, and edits `app.py` and `requirements.txt` to see which layers the build cache reuses.
