---
kind: quiz
id_key: 100-days/revision-5/quiz
course: 100-days-of-devops
section: revision-5
section_title: Revision & Test 5
section_position: 30
title: "Test 5: Images, Dockerfiles, multi-stage builds and registries"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Two images are built from the same base and differ only in their last COPY. What does a registry store when both are pushed?"
    options:
      - text: "The shared layers once, plus the different layer and two manifests"
        correct: true
      - text: "Two complete copies of everything"
      - text: "Only the second image, since it replaces the first"
      - text: "The shared layers twice, once per tag"
    explanation: "Blobs are addressed by digest, so identical layers are stored and uploaded once. Manifests are the small documents that list which blobs form each image."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A history entry reads ENV MODE=prod. How many layers does that instruction add?"
    options:
      - text: "None: it changes only the image config and is recorded as an empty-layer history entry"
        correct: true
      - text: "One small layer"
      - text: "One layer per variable"
      - text: "Two: one for the config and one for the manifest"
    explanation: "Only instructions that change the filesystem create layers. Metadata instructions change the config."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A Dockerfile has COPY . . followed by RUN npm ci. Builds are slow after every code change. What is the minimal fix?"
    options:
      - text: "COPY package.json and package-lock.json first, run npm ci, then COPY . ."
        correct: true
      - text: "Replace RUN with CMD"
      - text: "Add --no-cache to every build"
      - text: "Move EXPOSE to the top"
    explanation: "The install layer then depends only on the dependency manifests, so a code change reuses it."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A container ignores SIGTERM and docker stop always waits ten seconds. The Dockerfile ends with CMD node server.js. What is the likely cause and fix?"
    options:
      - text: "Shell form makes /bin/sh PID 1, which does not forward the signal; use exec form CMD [\"node\", \"server.js\"]"
        correct: true
      - text: "Node cannot receive signals"
      - text: "The image has too many layers"
      - text: "EXPOSE is missing"
    explanation: "In shell form the shell is the main process. Exec form starts the program directly as PID 1."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "The runtime image of a multi-stage build is built FROM the test stage so it \"already has the dependencies\". What is wrong?"
    options:
      - text: "Everything reachable from the last stage ships: test tools and test files end up in production; build it from the dependency stage instead"
        correct: true
      - text: "Nothing, stages are discarded automatically"
      - text: "Test stages cannot be inherited"
      - text: "The image becomes unsigned"
    explanation: "The final image is everything the last stage inherits or copies. Keep test tooling in a stage that production does not derive from."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You want a build to send only Dockerfile, requirements.txt and src/. Which .dockerignore does it most safely?"
    options:
      - text: "* then !Dockerfile, !requirements.txt, !src (an allow-list)"
        correct: true
      - text: "src"
      - text: "!*"
      - text: "**/*.md"
    explanation: "An allow-list fails closed. New files are ignored until someone adds them on purpose. Order matters: the exceptions come after the wildcard."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Why do release files prefer app@sha256:... over app:latest?"
    options:
      - text: "A digest names one exact image and is verified on pull; latest is a moving label"
        correct: true
      - text: "Digests download faster"
      - text: "latest is not allowed by registries"
      - text: "A digest hides the image from scanners"
    explanation: "Reproducibility: the digest guarantees the bytes you tested are the bytes you run."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: a team's Python service image is 1.4 GB, every build takes eight minutes even for a one-line change, a .env file with a database password was found inside the image, and production runs "whatever latest is" so a bad release could not be rolled back quickly. Describe how you would fix the Dockerfile, the build context, the build process and the release process. Cover layer order and caching, multi-stage builds and
      the base image, what goes in .dockerignore and why, how the leaked secret is handled (the image, the history and the credential itself), and how tags, digests and a rollback tag are used in the registry. Name the instructions, files and commands you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: copy dependency manifests before source and install in a cached layer; a multi-stage build with a slim runtime base and no compilers or test tools in the final stage; a .dockerignore (ideally an allow-list) excluding .git, .env, caches and docs; rotating the leaked password immediately because the image layers and registry copies remain readable, rebuilding without the file, deleting the old tags/digests where possible, and passing secrets at run time as files or env from a secret store; cleanup in the same RUN, --no-install-recommends, hadolint; immutable version tags, a moving stable/latest channel, deploying by digest, and a rollback by moving the channel to the previous version. Extra credit for scanning in CI and signing."
---
