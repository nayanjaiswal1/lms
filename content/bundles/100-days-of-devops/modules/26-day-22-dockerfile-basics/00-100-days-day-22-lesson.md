---
kind: lesson
stable_key: 100-days/day-22/lesson
course: 100-days-of-devops
section: day-22-dockerfile-basics
section_title: 'Day 22: Dockerfile basics'
section_position: 26
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 22: Writing and linting a Dockerfile'
estimated_minutes: 45
source:
  - original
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
