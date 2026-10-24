---
kind: lesson
id_key: 100-days/revision-5/lesson
course: 100-days-of-devops
section: revision-5
section_title: Revision & Test 5
section_position: 30
title: "Revision 5: Images, Dockerfiles, multi-stage builds and registries (days 21 to 25)"
position: 0
estimated_minutes: 15
source:
  - original
---

The first half of the Docker block: what an image is, how a Dockerfile turns into layers, how to keep builds fast and images small, and how images travel through a registry. Skim the recap, redo any lab you found slow, then take the test. These labs ran without a Docker daemon; running containers (`run`, `exec`, `logs`) comes back once a daemon lab is available.

## Day 21: Images and layers

- An image is a manifest (list of digests), a config (`Cmd`, `Env`, `User`, history) and layers (tar files). Only `RUN`, `COPY` and `ADD` create layers; `ENV`, `CMD`, `EXPOSE`, `WORKDIR` add metadata (`empty_layer` in the history).
- A layer is immutable and addressed by digest. Deleting a file later hides it but does not shrink the image. `crane manifest|config|blob` and `skopeo inspect` read all of it.

## Day 22: Dockerfile basics

- Order is cache design: `COPY requirements.txt`, `RUN pip install`, then `COPY . .`. Use an explicit tag, absolute `WORKDIR`, `COPY` over `ADD`, one `RUN` for update plus install plus cleanup.
- `ENTRYPOINT` is the executable and `CMD` its default arguments; both in exec form (JSON array) so the process is PID 1 and gets signals. `hadolint` finds the usual mistakes.

## Day 23: Multi-stage builds and caching

- Every `FROM` starts a stage; the last one is the image. `COPY --from=builder` takes artifacts across. Keep compilers and test tools out of the final stage; `--target` stops at a stage.
- Ask of any order: "if I change this file, which instruction is the first to rerun?" `ARG` is scoped to the stage that declares it.

## Day 24: .dockerignore and size

- The context is everything sent to the builder. `.dockerignore` patterns are relative to the root (`*.md` is root only, `**/*.md` is everywhere), the last match wins, `!` re-includes. An allow-list (`*` then `!src`) fails closed.
- Cleanup only saves space in the same `RUN` that created the files. `--no-install-recommends` and a multi-stage build shrink further.

## Day 25: Registries, tags and digests

- A registry stores blobs and manifests. A tag is a movable name; the digest is the identity. Pin deployments with `name@sha256:...`.
- Release with version tags that never move, a moving channel (`latest`, `stable`) and a rollback tag. Moving a tag uploads nothing.
