---
kind: quiz
id_key: 100-days/revision-6/quiz
course: 100-days-of-devops
section: revision-6
section_title: Revision & Test 6
section_position: 36
title: "Test 6: Compose, config, hardening and troubleshooting"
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
    prompt: "Your override file sets ports: [\"80:80\"] for a service whose base file has [\"8080:80\"]. The merged file publishes both. Why, and what fixes it?"
    options:
      - text: "Lists are appended when files are merged; mark the key !override to replace it"
        correct: true
      - text: "The later file is ignored for ports"
      - text: "Ports can never be overridden"
      - text: "The first file always wins"
    explanation: "Merge rules differ by type: scalars replace, maps merge, sequences append. !override changes that for one key."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A debug container should exist in the compose file but never start by default. What do you use?"
    options:
      - text: "profiles: [\"debug\"] on that service"
        correct: true
      - text: "restart: no"
      - text: "depends_on with a missing service"
      - text: "A comment"
    explanation: "A profiled service starts only when its profile is activated with --profile or COMPOSE_PROFILES."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "The api and db services share only the backend network, and web is only on frontend. Which statement is true?"
    options:
      - text: "web cannot connect to db; it can reach api only if api is also on frontend"
        correct: true
      - text: "web can reach db by service name"
      - text: "Networks only matter for published ports"
      - text: "db is reachable by every service in the project"
    explanation: "Reachability is per shared network. That is how a back tier is isolated."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "What is the difference between ${DB_HOST:-db} and ${DB_HOST:?set DB_HOST}?"
    options:
      - text: "The first falls back to db when the variable is unset or empty; the second stops with the message"
        correct: true
      - text: "They are identical"
      - text: "The first is an error, the second a default"
      - text: "The second only works in .env files"
    explanation: ":- is a default, :? is a requirement. Use a requirement where a silent default would hide a mistake."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A web app starts before Postgres accepts connections although depends_on: [db] is set. What is missing?"
    options:
      - text: "A healthcheck on db and depends_on with condition: service_healthy; the short form only waits for the container to start"
        correct: true
      - text: "A larger memory limit"
      - text: "EXPOSE 5432"
      - text: "A named volume"
    explanation: "Started is not ready. A healthcheck defines ready and the condition makes Compose wait for it."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A service mounts /var/run/docker.sock so a CI helper can start containers. What is the main risk?"
    options:
      - text: "Anything in that container can control the Docker daemon, which is equivalent to root on the host"
        correct: true
      - text: "Logs become slower"
      - text: "The container cannot use the network"
      - text: "It only exposes read-only metrics"
    explanation: "The daemon API can start privileged containers and mount the host filesystem."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "docker compose config fails with \"service api refers to undefined network backnet\". What is the right fix?"
    options:
      - text: "Declare backnet under the top-level networks key (or attach api to an existing network)"
        correct: true
      - text: "Restart the daemon"
      - text: "Remove all ports"
      - text: "Rename the project"
    explanation: "Every network a service uses has to be declared at the top level."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: you receive a compose project for a web shop. It runs as privileged root containers, the Docker socket is mounted, the database password sits in environment variables in the repository, the database is published on the host, services start in random order so the app often crashes at boot, there are two near identical files for dev and prod, and two services fight for port 8080. Describe how you would repair and improve it. Cover networks and published ports, secrets and variables, health and start order, runtime hardening options, how dev and prod differ without
      copying the file, and how you would find and verify each defect. Name the keys, files and commands you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: frontend and internal backend networks with only the web entry point published and db not published; secrets as files (secrets: with file: or an external store, *_FILE variables) and ${VAR:?} for required settings, nothing sensitive committed (.gitignore and .dockerignore); a healthcheck on the database and depends_on condition service_healthy; cap_drop ALL, read_only with tmpfs, no-new-privileges, non-root user, pids and memory limits, no privileged and no socket; one base compose.yaml plus compose.prod.yaml with !override where lists must be replaced, or profiles; unique host ports; docker compose config (and config -f a -f b) after every change and --profile checks. Extra credit for pinned digests and for scanning images in CI."
---
