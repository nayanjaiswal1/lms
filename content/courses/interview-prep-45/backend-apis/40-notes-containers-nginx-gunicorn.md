---
kind: lesson
id_key: interview-prep-45/note-containers-nginx-gunicorn
course: interview-prep-45
section: backend-apis
section_title: "APIs, Security & Deployment"
section_position: 11
section_group: "Backend"
title: "Notes: Containers, Nginx and Gunicorn Deployment"
position: 40
estimated_minutes: 25
source:
    - devops/devops.md
    - devops/devops 1.md
---

The Docker and containers lesson covers layers, multi-stage builds, compose and healthchecks. This lesson adds the interview-level vocabulary around it: what a container really is, image vs container, Nginx's six roles, the Gunicorn socket/service files behind Nginx, and a few ops snippets.

## What containerization is

Containerization packages an application with its dependencies so it runs the same everywhere.

| | Container | VM |
| --- | --- | --- |
| OS | Shares the host kernel | Full guest OS |
| Size | MBs | GBs |
| Startup | Seconds | Minutes |
| Isolation | Process level | Hardware level |
| Performance | Near-native | Hypervisor overhead |

Key concepts: **Image** (the class), **Container** (the object, a running instance), **Dockerfile** (the recipe), **Registry** (Docker Hub, ECR), **Orchestration** (Kubernetes).

How isolation works: **namespaces** isolate what a process can see (process, network, filesystem); **cgroups** limit and monitor what it can use (CPU, memory, I/O).

Benefits: portability, isolation, scalability, consistency, resource efficiency. Tools: Docker, Kubernetes, Podman (daemonless), Docker Compose.

Real-world example: a Node version mismatch between developers and the server is eliminated by shipping the runtime inside the image.

Interview one-liners: "Containers are lightweight, portable, isolated environments that share the host OS kernel." "Docker builds and runs containers; Kubernetes orchestrates them at scale."

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n40-container-q1", "type": "mcq",
      "prompt": "What do cgroups do for a container?",
      "options": [
        {"id":"a","text":"Isolate the filesystem view"},
        {"id":"b","text":"Limit and monitor CPU, memory and I/O"},
        {"id":"c","text":"Provide a separate kernel"},
        {"id":"d","text":"Build the image"}
      ], "correct": "b",
      "explanation": "Namespaces isolate what a process sees; cgroups cap and meter the resources it uses." },
    { "id": "backend-apis-n40-container-q2", "type": "mcq",
      "prompt": "Why do containers start in seconds while VMs take minutes?",
      "options": [
        {"id":"a","text":"They share the host kernel and do not boot a full guest OS"},
        {"id":"b","text":"They use hardware virtualization"},
        {"id":"c","text":"They are always smaller than 1 MB"},
        {"id":"d","text":"They skip networking"}
      ], "correct": "a",
      "explanation": "No guest OS boot is needed; a container is an isolated process on the host kernel." }
] }
```

## Image vs container

Analogy: the image is a cookie cutter, the container is a cookie.

| | Image | Container |
| --- | --- | --- |
| State | Static | Dynamic (running or stopped) |
| Storage | On disk | Memory plus a thin writable layer |
| Mutability | Read-only | Writable (changes are lost when the container is removed) |
| Creation | Built from a Dockerfile | Created with `docker run` |

```bash
docker build -t myapp .   # build an image from the Dockerfile
docker run myapp          # start a container from the image
docker ps                 # list running containers
docker images             # list local images
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n40-image-q1", "type": "mcq",
      "prompt": "You write a file inside a running container, then remove the container. What happens to the file?",
      "options": [
        {"id":"a","text":"It is saved into the image"},
        {"id":"b","text":"It is lost, because the writable layer goes away with the container (use a volume to persist)"},
        {"id":"c","text":"It moves to the registry"},
        {"id":"d","text":"It is kept in the Dockerfile"}
      ], "correct": "b",
      "explanation": "Images are read-only; container writes live in a thin layer that is discarded on removal." }
] }
```

## Nginx: six roles

1. **Reverse proxy**: forwards client requests to backend servers.
2. **Load balancer**: spreads traffic across instances (`round-robin`, `least_conn`, `ip_hash`).
3. **Static file server**: serves HTML/CSS/JS/images directly, fast.
4. **SSL/TLS termination**: handles HTTPS so the app speaks plain HTTP internally.
5. **Caching**: caches responses to cut backend load.
6. **Rate limiting / security**: throttles abusive clients and hides backend servers.

| Without Nginx | With Nginx |
| --- | --- |
| App handles TLS, static files and raw traffic itself | Nginx terminates TLS and serves static files |
| Single instance exposed directly | Load balanced across instances |
| No caching or throttling layer | Caching and rate limiting at the edge |
| Backend directly reachable | Backend hidden behind the proxy |

Deployment pattern:

```text
Client -> Nginx (80/443)
            /api -> App (port 3000)
            /    -> Static files
            Load balance -> Instance 1, 2, 3
```

Load balancing algorithm theory is in the load balancing lesson; the author also flagged studying 8 load balancer algorithms beyond round-robin, `least_conn` and `ip_hash`.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n40-nginx-q1", "type": "mcq",
      "prompt": "Which Nginx role lets your Django app speak plain HTTP internally while clients use HTTPS?",
      "options": [
        {"id":"a","text":"Static file server"},
        {"id":"b","text":"SSL/TLS termination"},
        {"id":"c","text":"Rate limiting"},
        {"id":"d","text":"Caching"}
      ], "correct": "b",
      "explanation": "Nginx terminates TLS at the edge and proxies plain HTTP to the app." },
    { "id": "backend-apis-n40-nginx-q2", "type": "mcq",
      "prompt": "Which Nginx balancing method keeps a given client IP on the same backend?",
      "options": [
        {"id":"a","text":"round-robin"},
        {"id":"b","text":"least_conn"},
        {"id":"c","text":"ip_hash"},
        {"id":"d","text":"random"}
      ], "correct": "c",
      "explanation": "ip_hash hashes the client address so it maps consistently to one server." }
] }
```

## Gunicorn behind Nginx: .sock, .service, .socket

Three files make Gunicorn a managed service:
- **`.sock`**: a Unix domain socket used for inter-process communication between Nginx and Gunicorn; faster than TCP on the same host.
- **`.service`**: the systemd unit that runs and manages the Gunicorn process.
- **`.socket`**: the systemd socket unit that creates the `.sock` and enables socket activation (systemd listens first and starts Gunicorn on the first connection).

Django must trust the proxy headers once TLS ends at Nginx: set `SECURE_PROXY_SSL_HEADER` (reads `X-Forwarded-Proto` so `request.is_secure()` is correct) and `CSRF_TRUSTED_ORIGINS` for the public HTTPS origin.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n40-gunicorn-q1", "type": "mcq",
      "prompt": "What is the job of the systemd `.socket` unit?",
      "options": [
        {"id":"a","text":"Run the Django migrations"},
        {"id":"b","text":"Create the Unix socket and start Gunicorn on first connection (socket activation)"},
        {"id":"c","text":"Terminate TLS"},
        {"id":"d","text":"Load balance across servers"}
      ], "correct": "b",
      "explanation": ".socket owns the listening socket; .service runs Gunicorn; Nginx talks to the .sock." },
    { "id": "backend-apis-n40-gunicorn-q2", "type": "mcq",
      "prompt": "Why set SECURE_PROXY_SSL_HEADER when Nginx terminates TLS?",
      "options": [
        {"id":"a","text":"So Django can tell the original request was HTTPS via X-Forwarded-Proto"},
        {"id":"b","text":"To disable CSRF"},
        {"id":"c","text":"To enable gzip"},
        {"id":"d","text":"To change the Unix socket path"}
      ], "correct": "a",
      "explanation": "Without it Django sees plain HTTP from the proxy and mishandles secure-cookie and redirect logic." }
] }
```

## Ops snippets: WSL DNS fix and cloned-VM identity

WSL with systemd-resolved, when DNS breaks:

```bash
sudo rm /etc/resolv.conf
sudo ln -s /run/systemd/resolve/resolv.conf /etc/resolv.conf
```

A cloned Linux VM shares the original's machine-id, so clones collide on DHCP leases and systemd identity. Reset it and the hostname:

```bash
sudo rm -rf /etc/machine-id
sudo systemd-machine-id-setup
sudo hostnamectl set-hostname nayan
hostname
sudo reboot
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n40-ops-q1", "type": "mcq",
      "prompt": "Two cloned VMs get the same DHCP address and confuse the network. What is the likely cause and fix?",
      "options": [
        {"id":"a","text":"Shared /etc/machine-id; regenerate it with systemd-machine-id-setup and set a unique hostname"},
        {"id":"b","text":"Different kernels; reinstall"},
        {"id":"c","text":"Docker bridge conflict; restart Docker"},
        {"id":"d","text":"Nginx cache; clear it"}
      ], "correct": "a",
      "explanation": "Clones that keep one machine-id present the same identity to DHCP and systemd." }
] }
```

## CI/CD sketch and 40 Days of Kubernetes start

CI/CD target setup: self-hosted GitLab; the React + Django + Celery + Redis stack all containerized; Dev and Staging mirror production; GitLab Runners auto-deploy to Kubernetes clusters (Minikube or k3s for the lower environments).

"40 Days of Kubernetes" notes, days 1-3:
- Setup: `alias k=kubectl` in `~/.bash_profile`, then `source ~/.bash_profile`.
- Day 1: Docker vs VM (containers share the host kernel).
- Day 2: basic Docker commands.
- Day 3: multi-stage builds (covered in the Docker lesson).

The Kubernetes architecture and kubectl lesson in this section continues from here.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n40-cicd-q1", "type": "mcq",
      "prompt": "Why mirror production in Dev and Staging environments?",
      "options": [
        {"id":"a","text":"To catch environment-specific failures before production"},
        {"id":"b","text":"To avoid writing tests"},
        {"id":"c","text":"To reduce image size"},
        {"id":"d","text":"To skip code review"}
      ], "correct": "a",
      "explanation": "Parity makes a pass in staging a meaningful signal for production." }
] }
```

## Key takeaways

- Containers share the host kernel; namespaces isolate, cgroups limit; image = class, container = object with a throwaway writable layer.
- Nginx: reverse proxy, load balancer, static server, TLS termination, caching, rate limiting.
- Gunicorn: `.socket` activates, `.service` runs, `.sock` is the fast local link; tell Django about the proxy headers.
- Clone VMs need a fresh machine-id and hostname.
