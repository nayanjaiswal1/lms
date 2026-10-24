---
kind: lesson
id_key: 100-days/day-22/lesson
course: 100-days-of-devops
section: day-22-dockerfile-basics
section_title: "Day 22: Dockerfile basics"
section_position: 26
title: "Day 22: Writing and linting a Dockerfile"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-docker-sysbox:27
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-22
    mkdir -p "$D/app" "$D/broken" "$D/cli"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/app/app.py" <<'EOT'
    import http.server
    import os

    HERE = os.path.dirname(os.path.abspath(__file__))
    MESSAGE = open(os.path.join(HERE, "message.txt")).read().strip()


    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            body = (MESSAGE + "\n").encode()
            self.send_response(200)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, *args):
            pass


    http.server.HTTPServer(("0.0.0.0", 8080), Handler).serve_forever()
    EOT
      echo "hello from the app" > "$D/app/message.txt"
      printf '# This lab has no internet, so the app uses only the standard library.\n# Third-party packages would be listed here, one per line.\n' > "$D/app/requirements.txt"
      cat > "$D/broken/Dockerfile" <<'EOT'
    FROM python:latest
    RUN mkdir -p /srv
    RUN echo built > /srv/BUILD
    ADD app.py /srv/app.py
    WORKDIR srv
    USER root
    CMD python3 /srv/app.py
    EOT
      cat > "$D/broken/app.py" <<'EOT'
    import http.server
    import os

    MESSAGE = os.environ.get("MESSAGE", "service up")


    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            body = (MESSAGE + "\n").encode()
            self.send_response(200)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, *args):
            pass


    http.server.HTTPServer(("0.0.0.0", 8080), Handler).serve_forever()
    EOT
      printf '#!/bin/sh\necho "running with: $@"\n' > "$D/cli/run.sh"
      chmod +x "$D/cli/run.sh"
      echo "Only python:3.12-alpine, alpine:3.20 and busybox:1.36 are available here (no internet). Build with docker build, lint with hadolint." > "$D/README.txt"
      touch "$D/.seeded"
    fi
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: app-dockerfile
    title: Write a Dockerfile for the app that caches well
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      In `/home/labuser/work/day-22/app` there is a small Python web app (`app.py`, `message.txt`, `requirements.txt`). Write `/home/labuser/work/day-22/app/Dockerfile` for it:

      - start from `python:3.12-alpine` (an explicit tag, never `latest`; there is no internet, so this is the Python image available here)
      - an absolute `WORKDIR`
      - copy `requirements.txt` first, install with `pip install -r requirements.txt`, and only then copy the rest of the source
      - document port 8080 with `EXPOSE`
      - start the app with a `CMD` in exec form

      Check it with `docker build -t day22-app app` and `docker run -d -p 8080:8080 day22-app`, then `curl localhost:8080`. `hadolint` must report nothing at warning level. The check builds your Dockerfile itself, runs the app, and edits `app.py` and `requirements.txt` to see which layers the build cache reuses.
    verification_script: |
      D=/home/labuser/work/day-22; A=$D/app
      [ -s "$A/Dockerfile" ] || { echo "write the Dockerfile at /home/labuser/work/day-22/app/Dockerfile"; exit 1; }
      out=$(cd / && hadolint --no-color --failure-threshold warning "$A/Dockerfile" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      T=agv22a-$$; W=$(mktemp -d); L=$(mktemp)
      trap 'docker rm -f $T-c >/dev/null 2>&1; docker rmi -f $T >/dev/null 2>&1; rm -rf "$W" "$L"' EXIT
      cp -a "$A/." "$W/"
      tok=tok$RANDOM$RANDOM; echo "$tok" > "$W/message.txt"
      echo "# new $RANDOM$RANDOM" >> "$W/requirements.txt"
      step_of() { sed -n 's/^#\([0-9][0-9]*\) \[.*\] RUN .*pip install.*/\1/p' "$1" | head -1; }
      docker build --progress=plain -t $T "$W" >"$L" 2>&1 || { echo "docker build fails:"; tail -5 "$L"; exit 1; }
      s=$(step_of "$L")
      { [ -n "$s" ] && ! grep -q "^#$s CACHED" "$L"; } || { echo "a new requirements.txt must re-run the pip install step: it has to depend on requirements.txt (COPY requirements.txt, then RUN pip install -r requirements.txt)"; exit 1; }
      cfg=$(docker image inspect $T --format '{{json .Config}}')
      echo "$cfg" | jq -e '.ExposedPorts["8080/tcp"] != null' >/dev/null || { echo "document the port with EXPOSE 8080"; exit 1; }
      echo "$cfg" | jq -e '(.WorkingDir | startswith("/")) and .WorkingDir != "/"' >/dev/null || { echo "set an absolute WORKDIR"; exit 1; }
      echo "$cfg" | jq -e '(.Cmd[0] != "/bin/sh") and ((.Cmd | join(" ")) | contains("app.py"))' >/dev/null || { echo 'CMD must be in exec form and start app.py, for example CMD ["python", "app.py"]'; exit 1; }
      docker run -d --name $T-c -p 127.0.0.1::8080 $T >/dev/null || { echo "the container does not start"; exit 1; }
      port=$(docker port $T-c 8080/tcp | head -1 | sed 's/.*://')
      got=""
      for i in $(seq 1 30); do got=$(curl -sf -m 1 "localhost:$port") && break; sleep 0.2; done
      [ "$got" = "$tok" ] || { echo "the app does not answer on port 8080 with the content of message.txt (copy the whole source with COPY . .)"; exit 1; }
      echo "# edit $RANDOM$RANDOM" >> "$W/app.py"
      docker build --progress=plain -t $T "$W" >"$L" 2>&1 || { echo "docker build fails after editing app.py"; exit 1; }
      s=$(step_of "$L")
      { [ -n "$s" ] && grep -q "^#$s CACHED" "$L"; } || { echo "editing app.py re-ran pip install: copy requirements.txt, install, and only then COPY . ."; exit 1; }
    hint_context: |
      Hint 1: Instructions run top to bottom and each `COPY`/`RUN` is one layer; the build cache reuses layers until the first instruction whose inputs changed.
      Hint 2: Copy only `requirements.txt`, run `pip install`, then `COPY . .`: a source edit then reuses the slow dependency layer. Test it: change `app.py`, rebuild, and look for `CACHED` next to the pip step.
      Hint 3: FROM python:3.12-alpine / WORKDIR /app / COPY requirements.txt . / RUN pip install --no-cache-dir -r requirements.txt / COPY . . / EXPOSE 8080 / CMD ["python", "app.py"]
    explanation_context: |
      The build cache is keyed on the instruction and, for COPY, on the content of the files it copies. If the source is copied before the install, every code edit invalidates the install layer and reinstalls all dependencies. Putting the rarely changing input (requirements) first keeps the expensive layer cached. The verifier builds your Dockerfile in a scratch copy, edits the source and rebuilds, and reads the build log: the pip step has to be CACHED after an `app.py` edit and has to run again after a `requirements.txt` edit. hadolint checks the file against known pitfalls.
    solution_script: |
      cat > /home/labuser/work/day-22/app/Dockerfile <<'EOT'
      FROM python:3.12-alpine
      WORKDIR /app
      COPY requirements.txt .
      RUN pip install --no-cache-dir -r requirements.txt
      COPY . .
      EXPOSE 8080
      CMD ["python", "app.py"]
      EOT
  - id_key: fix-broken
    title: Repair a Dockerfile full of classic mistakes
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-22/broken/Dockerfile` is full of habits that hurt (and it does not even build here: there is no `python:latest` in this offline lab). Run `hadolint broken/Dockerfile` and fix the file in place, keeping what it does: a Python base (`python:3.12-alpine` is the one available), the file `/srv/BUILD`, `app.py` at `/srv/app.py`, `/srv` as the working directory, started by `python3 /srv/app.py`.

      Two more demands: the container must not run as root (create a user with `adduser -D app` and switch to it), and `hadolint --failure-threshold info broken/Dockerfile` must pass without any `hadolint ignore` comment.

      The check builds the image, runs it with a message it picks itself in the `MESSAGE` environment variable, and looks inside the running container.
    verification_script: |
      D=/home/labuser/work/day-22; B=$D/broken
      [ -s "$B/Dockerfile" ] || { echo "broken/Dockerfile is missing"; exit 1; }
      grep -qi 'hadolint ignore' "$B/Dockerfile" && { echo "fix the problems instead of silencing hadolint"; exit 1; }
      out=$(cd / && hadolint --no-color --failure-threshold info "$B/Dockerfile" 2>&1) || { echo "hadolint still reports problems:"; echo "$out" | head -8; exit 1; }
      T=agv22b-$$; W=$(mktemp -d); L=$(mktemp)
      trap 'docker rm -f $T-c >/dev/null 2>&1; docker rmi -f $T >/dev/null 2>&1; rm -rf "$W" "$L"' EXIT
      cp -a "$B/." "$W/"
      docker build -q -t $T "$W" >"$L" 2>&1 || { echo "docker build fails:"; tail -5 "$L"; exit 1; }
      cfg=$(docker image inspect $T --format '{{json .Config}}')
      echo "$cfg" | jq -e '.WorkingDir == "/srv"' >/dev/null || { echo "the working directory must be /srv (WORKDIR /srv)"; exit 1; }
      echo "$cfg" | jq -e '(.User // "") as $u | $u != "" and $u != "root" and $u != "0"' >/dev/null || { echo "the image must run as a non-root user (USER app)"; exit 1; }
      tok=msg$RANDOM$RANDOM
      docker run -d --name $T-c -e MESSAGE=$tok -p 127.0.0.1::8080 $T >/dev/null || { echo "the container does not start"; exit 1; }
      port=$(docker port $T-c 8080/tcp | head -1 | sed 's/.*://')
      got=""
      for i in $(seq 1 30); do got=$(curl -sf -m 1 "localhost:$port") && break; sleep 0.2; done
      [ "$got" = "$tok" ] || { echo "the app does not answer on port 8080 with the MESSAGE value (is /srv/app.py started?)"; exit 1; }
      [ "$(docker exec $T-c cat /srv/BUILD 2>/dev/null)" = "built" ] || { echo "/srv/BUILD with the text built must still exist"; exit 1; }
      [ "$(docker exec $T-c id -u)" != "0" ] || { echo "the container still runs as root"; exit 1; }
      docker exec $T-c cat /proc/1/cmdline | tr '\0' ' ' | grep -q '^python3\? /srv/app.py' || { echo "python must be process 1 running /srv/app.py: use the exec form CMD [\"python3\", \"/srv/app.py\"]"; exit 1; }
    hint_context: |
      Hint 1: Run `hadolint broken/Dockerfile` and read each rule id (DL3007, DL3059, DL3020, DL3000, DL3002, DL3025).
      Hint 2: Pin the tag; merge consecutive `RUN` lines; use `COPY` for local files; make `WORKDIR` absolute; write `CMD` as a JSON array; end with a non-root `USER`.
      Hint 3: FROM python:3.12-alpine / RUN mkdir -p /srv && echo built > /srv/BUILD && adduser -D app / COPY app.py /srv/app.py / WORKDIR /srv / USER app / CMD ["python3", "/srv/app.py"]
    explanation_context: |
      `latest` is a moving target (the same Dockerfile builds different images over time). Several `RUN` lines make needless layers. `ADD` also unpacks archives and fetches URLs, so `COPY` states the intent. A relative `WORKDIR` depends on the previous one. A container running as root gives an attacker root inside it. Shell-form `CMD` wraps the process in `/bin/sh -c`, so process 1 is a shell and signals such as `SIGTERM` often never reach the app. The verifier looks at process 1 of the running container to tell the forms apart.
    solution_script: |
      cat > /home/labuser/work/day-22/broken/Dockerfile <<'EOT'
      FROM python:3.12-alpine
      RUN mkdir -p /srv && echo built > /srv/BUILD && adduser -D app
      COPY app.py /srv/app.py
      WORKDIR /srv
      USER app
      CMD ["python3", "/srv/app.py"]
      EOT
  - id_key: entrypoint-cmd
    title: Combine ENTRYPOINT and CMD
    points: 25
    is_stateful: true
    verify_timeout_seconds: 30
    description: |
      In `/home/labuser/work/day-22/cli` there is a script `run.sh`. Write `/home/labuser/work/day-22/cli/Dockerfile` (base `alpine:3.20`) so that the container behaves like a command: `run.sh` is copied to `/usr/local/bin/run.sh`, the **entrypoint** is that script, and the **default arguments** are `--port 8080`, so that running the image with other arguments replaces only the port.

      Both instructions must be in exec form. Try it with `docker build -t day22-cli cli`, `docker run --rm day22-cli` and `docker run --rm day22-cli --port 9000`.
    verification_script: |
      D=/home/labuser/work/day-22; C=$D/cli
      [ -s "$C/Dockerfile" ] || { echo "write /home/labuser/work/day-22/cli/Dockerfile"; exit 1; }
      out=$(cd / && hadolint --no-color --failure-threshold warning "$C/Dockerfile" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      T=agv22c-$$; L=$(mktemp)
      trap 'docker rmi -f $T >/dev/null 2>&1; rm -f "$L"' EXIT
      docker build -q -t $T "$C" >"$L" 2>&1 || { echo "docker build fails:"; tail -5 "$L"; exit 1; }
      cfg=$(docker image inspect $T --format '{{json .Config}}')
      echo "$cfg" | jq -e '.Entrypoint == ["/usr/local/bin/run.sh"]' >/dev/null || { echo 'ENTRYPOINT must be exactly ["/usr/local/bin/run.sh"] in exec form'; exit 1; }
      echo "$cfg" | jq -e '.Cmd == ["--port", "8080"]' >/dev/null || { echo 'CMD must hold only the default arguments: ["--port", "8080"]'; exit 1; }
      [ "$(docker run --rm $T 2>&1)" = "running with: --port 8080" ] || { echo "docker run IMAGE must print: running with: --port 8080"; exit 1; }
      p=$((20000 + RANDOM % 9000))
      [ "$(docker run --rm $T --port $p --verbose 2>&1)" = "running with: --port $p --verbose" ] || { echo "arguments given to docker run must replace only CMD and reach run.sh"; exit 1; }
    hint_context: |
      Hint 1: `ENTRYPOINT` is the executable, `CMD` is its default arguments; arguments given to `docker run IMAGE ...` replace `CMD` only.
      Hint 2: Exec form is a JSON array: `ENTRYPOINT ["/usr/local/bin/run.sh"]`. Shell form runs under `/bin/sh -c` and ignores `CMD` arguments.
      Hint 3: COPY run.sh /usr/local/bin/run.sh / ENTRYPOINT ["/usr/local/bin/run.sh"] / CMD ["--port", "8080"]
    explanation_context: |
      Docker joins ENTRYPOINT and CMD into the final command line: `docker run img` starts `run.sh --port 8080`, and `docker run img --port 9000` starts `run.sh --port 9000`. A CMD that holds the whole command would be replaced as a whole, and a shell-form ENTRYPOINT would drop CMD completely and wrap the process in a shell. The verifier runs the image with and without arguments to see the difference. Splitting executable and arguments is the pattern behind images that feel like tools (`docker run ... aws s3 ls`).
    solution_script: |
      cat > /home/labuser/work/day-22/cli/Dockerfile <<'EOT'
      FROM alpine:3.20
      COPY run.sh /usr/local/bin/run.sh
      ENTRYPOINT ["/usr/local/bin/run.sh"]
      CMD ["--port", "8080"]
      EOT
---

This lab has a real Docker daemon. You write Dockerfiles, build them with `docker build`, run what you built, and let `hadolint` lint them. There is no internet, so you build only from the images already in the daemon (`python:3.12-alpine`, `alpine:3.20`, `busybox:1.36`); everything else you need is already inside them. The reasoning about layers and cache is the same one a build with a registry follows.

## Instructions, layers and the build cache

A Dockerfile is a recipe read from top to bottom. `FROM` chooses the base image, `WORKDIR` sets the directory for the following steps, `COPY` brings files from the build context, `RUN` executes a command and keeps the resulting filesystem change, `EXPOSE` documents a port, `CMD` sets the default command. Every `RUN`, `COPY` and `ADD` is one layer (day 21), and the build cache reuses a layer as long as the instruction and, for `COPY`, the copied files are unchanged. At the first changed instruction the cache is dropped for everything below it. `docker build` prints `CACHED` next to every step it reused.

That is why the order is a design decision: put what changes rarely (the dependency list) before what changes often (your source).

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
EXPOSE 8080
CMD ["python", "app.py"]
```

```bash
docker build -t day22-app app
docker run -d --name web -p 8080:8080 day22-app
curl localhost:8080
docker rm -f web
```

[[lab-task:1]]

## Linting: hadolint and the usual mistakes

`hadolint` reads a Dockerfile and reports known problems with a rule id (`DL3xxx`, plus ShellCheck rules for the commands in `RUN`). The recurring ones: an unpinned or `latest` tag (the build changes under you), `apt-get update` alone in a layer (stale cache, lists left in the image), `ADD` where `COPY` is meant, a relative `WORKDIR`, several `RUN` lines in a row, a final `USER root`, and shell-form `CMD`. Fixing them makes builds repeatable and images smaller and safer. Rules can be silenced for one line with `# hadolint ignore=DL3008` when you decide on purpose.

```bash
hadolint Dockerfile
hadolint --failure-threshold warning Dockerfile   # exit code 1 only for warning and above
```

[[lab-task:2]]

## ENTRYPOINT, CMD and the two forms

`CMD` is the default command and is replaced entirely by whatever you pass to `docker run IMAGE ...`. `ENTRYPOINT` is the fixed executable; with it, `CMD` becomes its default arguments and the arguments you pass replace only `CMD`. Each instruction has two forms. The **exec form** is a JSON array (`["python", "app.py"]`): the process is started directly and receives signals such as `SIGTERM` when the container stops. The **shell form** (`python app.py`) runs `/bin/sh -c "python app.py"`, so the shell is process 1 and often swallows signals, which means slow, forced stops. Use exec form for both unless you need shell features on purpose.

```dockerfile
ENTRYPOINT ["/usr/local/bin/run.sh"]
CMD ["--port", "8080"]
```

```bash
docker run --rm day22-cli                  # run.sh --port 8080
docker run --rm day22-cli --port 9000      # run.sh --port 9000
docker image inspect day22-cli --format '{{json .Config.Entrypoint}} {{json .Config.Cmd}}'
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d22-q1",
      "type": "mcq",
      "prompt": "You edit one line of app.py and rebuild. The pip install step runs again and takes two minutes. What is the most likely cause?",
      "options": [
        {
          "id": "a",
          "text": "COPY . . comes before RUN pip install, so the changed source invalidates the cache of the install layer"
        },
        {
          "id": "b",
          "text": "pip never uses a cache"
        },
        {
          "id": "c",
          "text": "EXPOSE invalidates the cache"
        },
        {
          "id": "d",
          "text": "The base image was deleted"
        }
      ],
      "correct": "a",
      "explanation": "Copying everything first makes the install layer depend on every source file. Copy the dependency list, install, then copy the source."
    },
    {
      "id": "d22-q2",
      "type": "mcq",
      "prompt": "docker stop takes 10 seconds and then kills the container. The Dockerfile ends with CMD python app.py. What is the likely fix?",
      "options": [
        {
          "id": "a",
          "text": "Use exec form, CMD [\"python\", \"app.py\"], so the app is process 1 and receives SIGTERM"
        },
        {
          "id": "b",
          "text": "Add EXPOSE 8080"
        },
        {
          "id": "c",
          "text": "Use ADD instead of COPY"
        },
        {
          "id": "d",
          "text": "Use a bigger base image"
        }
      ],
      "correct": "a",
      "explanation": "Shell form starts /bin/sh as process 1, which typically does not forward SIGTERM. After the grace period the daemon sends SIGKILL."
    }
  ]
}
```
