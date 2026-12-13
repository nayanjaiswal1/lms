---
kind: lesson
stable_key: 100-days/day-21/lesson
course: 100-days-of-devops
section: day-21-images-layers
section_title: 'Day 21: Images and layers'
section_position: 25
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 21: What is inside an image: layers, config and history'
estimated_minutes: 40
source:
  - original
---

Today you read an image like a detective. This lab has a real Docker daemon with an image `app:1.0` already built into it. An image is only files plus a config, and `docker image inspect`, `docker history` and `docker save` show all of it: the layers, the config and the build history.

## An image is a config and a stack of layers

An image consists of three kinds of objects. The **config** holds the defaults a container starts with (`Cmd`, `Env`, `User`, `ExposedPorts`, `WorkingDir`) and the build **history**. A **layer** is a tar file with filesystem changes; the container's filesystem is the layers applied in order, each identified by a `sha256` digest. A **manifest** lists the config and the layers; you meet it when you export or push an image.

```bash
docker image inspect app:1.0 | jq '.[0].Config'
docker image inspect app:1.0 | jq '.[0].RootFS.Layers'
docker history app:1.0
docker save app:1.0 | tar -tv        # manifest.json, the config and one tarball per layer
```

Only instructions that change files (`RUN`, `COPY`, `ADD`) produce a layer. `ENV`, `CMD`, `EXPOSE`, `LABEL` and `USER` change the config only, so the history has more entries than the image has layers. In `docker history` those metadata steps show size `0B`.

[[lab-task:1]]

## Size lives in layers

Each layer has a size and a digest. Because layers are immutable and content addressed, two images that share a base share its layers, and the daemon and a registry store them once. The history column `CREATED BY` tells you which instruction made a layer, which is how you find the step that bloats an image: a package or dependency install is usually the largest, and a later `rm` cannot shrink it because deleting a file in a new layer only hides it.

```bash
docker history --no-trunc --human=false app:1.0
docker history --no-trunc --human=false --format '{{.Size}}|{{.CreatedBy}}' app:1.0
```

[[lab-task:2]]

## Adding a layer

Building an image is stacking: take a base, add a layer, write a new config that lists the old layer digests plus the new one. Because the old layers already exist in the daemon, only the new layer is stored. A `COPY` in a Dockerfile boils down to exactly this.

```bash
printf 'FROM app:1.0\nCOPY hello.txt /srv/hello.txt\n' > Dockerfile
docker build -t app:1.1 .
docker image inspect app:1.1 --format '{{len .RootFS.Layers}}'
```

Names are only labels: `docker tag app:1.0 app:1.1` would give the same image two names without adding a layer.

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d21-q1",
      "type": "mcq",
      "prompt": "A Dockerfile has 12 instructions, 4 of them RUN, COPY or ADD. How many layers does the image most likely have?",
      "options": [
        {
          "id": "a",
          "text": "4: only filesystem-changing instructions create layers"
        },
        {
          "id": "b",
          "text": "12: every instruction makes a layer"
        },
        {
          "id": "c",
          "text": "1: Docker squashes everything"
        },
        {
          "id": "d",
          "text": "8: the metadata ones"
        }
      ],
      "correct": "a",
      "explanation": "ENV, CMD, EXPOSE, WORKDIR, USER and similar only change the config. They show up in the history but add no layer."
    },
    {
      "id": "d21-q2",
      "type": "mcq",
      "prompt": "A RUN step downloads a 200 MB archive, and a later RUN step deletes it. Why is the image still 200 MB bigger?",
      "options": [
        {
          "id": "a",
          "text": "The first layer still contains the file; the delete only hides it in a layer above"
        },
        {
          "id": "b",
          "text": "Deleting files is not allowed in images"
        },
        {
          "id": "c",
          "text": "The registry never compresses layers"
        },
        {
          "id": "d",
          "text": "The history keeps a copy outside the layers"
        }
      ],
      "correct": "a",
      "explanation": "Layers are immutable. Download, use and delete inside one RUN (or in a build stage you throw away) so the bytes never land in a kept layer."
    }
  ]
}
```
