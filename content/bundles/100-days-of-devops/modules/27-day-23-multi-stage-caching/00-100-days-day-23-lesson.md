---
kind: lesson
stable_key: 100-days/day-23/lesson
course: 100-days-of-devops
section: day-23-multi-stage-caching
section_title: 'Day 23: Multi-stage builds and caching'
section_position: 27
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 23: Small final images and builds that reuse the cache'
estimated_minutes: 50
source:
  - original
---

This lab has a real Docker daemon. You write the Dockerfiles, build them, run the result and watch the build cache work. There is no internet, so builds use only the images in the daemon (`python:3.12-alpine`, `alpine:3.20`, `busybox:1.36`); where a real project would run `go build` or `cargo build`, a small `compile.py` stands in for the compiler. The ideas are those of a real build.

## Multi-stage builds

A Dockerfile may contain several `FROM` lines. Each starts a **stage**; only the last one becomes the image, the others exist to produce files. The classic case is compiled software: build in a stage with the compiler, copy the result into a small stage that only runs it.

```dockerfile
FROM python:3.12-alpine AS builder
WORKDIR /src
COPY . .
RUN python compile.py /out

FROM alpine:3.20
COPY --from=builder /out/app /usr/local/bin/app
CMD ["/usr/local/bin/app"]
```

The final image has no compiler, no source and no build cache. Smaller images pull faster and expose less to attackers. Compare the result with `docker images` and look inside with `docker run --rm --entrypoint sh IMAGE -c 'ls /'`.

[[lab-task:1]]

## Cache order, measured

The cache rule is simple: an instruction is reused when it and its inputs are unchanged and every instruction above it was reused. For `COPY` the inputs are the file contents. So list inputs from least to most often changed. Dependency manifests change rarely, source code constantly. Copy the manifest, install, then copy the source. You can measure any order: change one file, rebuild with `docker build --progress=plain .`, and read which steps say `CACHED`.

```dockerfile
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
```

[[lab-task:2]]

## Stages as a graph, targets and build arguments

Stages can build on each other (`FROM deps AS test`) and copy from each other (`COPY --from=deps`). The final image is everything the last stage reaches, including every layer it is built on. That lets one Dockerfile serve several jobs: `docker build --target test .` stops at the test stage and runs the tests, a normal build ends at `runtime`. Keep test tools out of the stages the runtime depends on; deleting them later does not remove the layer that added them. `ARG` values come from `--build-arg` and are scoped to the stage that declares them, so declare one where you use it.

```dockerfile
FROM deps AS runtime
ARG VERSION=dev
LABEL version=$VERSION
COPY app.py .
```

```bash
docker build --target test stages
docker build --build-arg VERSION=2.0 -t day23-stages stages
docker image inspect day23-stages --format '{{json .Config.Labels}}'
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d23-q1",
      "type": "mcq",
      "prompt": "Why can a multi-stage build make an image smaller even though the builder stage is big?",
      "options": [
        {
          "id": "a",
          "text": "Only the last stage becomes the image; files from the builder are copied out explicitly and the rest is discarded"
        },
        {
          "id": "b",
          "text": "Docker compresses earlier stages"
        },
        {
          "id": "c",
          "text": "Stages share layers so size is split"
        },
        {
          "id": "d",
          "text": "The builder stage is deleted from the registry"
        }
      ],
      "correct": "a",
      "explanation": "Stages are separate filesystems. The image contains the last stage only, plus whatever you COPY --from an earlier one."
    },
    {
      "id": "d23-q2",
      "type": "mcq",
      "prompt": "A Dockerfile declares ARG VERSION before the first FROM and the last stage runs LABEL version=$VERSION. The label is empty. Why?",
      "options": [
        {
          "id": "a",
          "text": "An ARG before FROM is only visible to FROM lines; redeclare it inside the stage"
        },
        {
          "id": "b",
          "text": "LABEL cannot use variables"
        },
        {
          "id": "c",
          "text": "ARG values are only available at run time"
        },
        {
          "id": "d",
          "text": "Labels are removed by the cache"
        }
      ],
      "correct": "a",
      "explanation": "Build args are scoped. Declaring ARG VERSION again after FROM brings it into the stage."
    }
  ]
}
```
