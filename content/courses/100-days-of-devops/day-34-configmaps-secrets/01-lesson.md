---
kind: lesson
id_key: 100-days/day-34/lesson
course: 100-days-of-devops
section: day-34-configmaps-secrets
section_title: "Day 34: ConfigMaps and Secrets"
section_position: 40
title: "Day 34: Configuration and secrets without rebuilding the image"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-k8s:1.31
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    D=/home/labuser/work/day-34
    mkdir -p "$D/.orig"
    # Seeded once: a re-run must keep the same password the student already stored.
    if [ ! -e "$D/.seeded" ]; then
      printf 'server.port=8080\nserver.mode=cluster\ncache.ttl=300\n' > "$D/app.properties"
      head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 16 > "$D/.orig/password.txt"
      cp "$D/.orig/password.txt" "$D/password.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: configmap
    title: Create a ConfigMap from a literal and a file
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-34/` is the file `app.properties`. Create the ConfigMap `app-config` with two keys:

      - `LOG_LEVEL` with the value `debug`
      - `app.properties` holding the exact content of that file

      Show it with `kubectl get configmap app-config -o yaml`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-34
      l=$(kubectl get configmap app-config -o jsonpath='{.data.LOG_LEVEL}' 2>/dev/null) || { echo "ConfigMap app-config not found"; exit 1; }
      test "$l" = debug || { echo "LOG_LEVEL must be debug (got '$l')"; exit 1; }
      kubectl get configmap app-config -o jsonpath='{.data.app\.properties}' > /tmp/d34-cm.$$
      cmp -s /tmp/d34-cm.$$ "$D/app.properties"; r=$?; rm -f /tmp/d34-cm.$$
      test $r = 0 || { echo "the key app.properties must contain exactly the content of $D/app.properties"; exit 1; }
    hint_context: |
      Hint 1: `kubectl create configmap --help` lists `--from-literal` and `--from-file`.
      Hint 2: `--from-file=app.properties` uses the file name as the key; `--from-file=KEY=path` chooses another key.
      Hint 3: `cd /home/labuser/work/day-34 && kubectl create configmap app-config --from-literal=LOG_LEVEL=debug --from-file=app.properties`.
    explanation_context: |
      A ConfigMap stores non-sensitive configuration as key/value pairs so that the same image runs in every environment with different settings. A value can be a short string or a whole file. It is a normal API object, limited to 1 MiB, in one namespace. Keeping configuration outside the image means a change does not need a rebuild, but the pod still has to pick it up, which is the subject of the next two tasks.
    solution_script: |
      cd /home/labuser/work/day-34
      kubectl delete configmap app-config --ignore-not-found >/dev/null
      kubectl create configmap app-config --from-literal=LOG_LEVEL=debug --from-file=app.properties
  - id_key: secret
    title: Store the database password in a Secret
    points: 25
    is_stateful: true
    description: |
      The file `password.txt` in `/home/labuser/work/day-34/` holds the database password. Create the Secret `db-creds` (type Opaque) with two keys: `username` with the value `app` and `password` with the exact content of `password.txt`.

      Then look at how it is stored: `kubectl get secret db-creds -o yaml`, and decode the password with `base64 -d`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-34
      t=$(kubectl get secret db-creds -o jsonpath='{.type}|{.data.username}' 2>/dev/null) || { echo "Secret db-creds not found"; exit 1; }
      test "$t" = "Opaque|$(printf app | base64)" || { echo "db-creds must be type Opaque with username app (got $t)"; exit 1; }
      kubectl get secret db-creds -o jsonpath='{.data.password}' | base64 -d > /tmp/d34-sec.$$ 2>/dev/null
      cmp -s /tmp/d34-sec.$$ "$D/.orig/password.txt"; r=$?; rm -f /tmp/d34-sec.$$
      test $r = 0 || { echo "the key password must contain exactly the content of password.txt, without added characters"; exit 1; }
    hint_context: |
      Hint 1: `kubectl create secret generic db-creds --help`; it takes the same `--from-literal` and `--from-file` flags as a ConfigMap.
      Hint 2: `--from-file=password=password.txt` stores the file content under the key `password`.
      Hint 3: `kubectl create secret generic db-creds --from-literal=username=app --from-file=password=/home/labuser/work/day-34/password.txt`. Avoid `echo`, which appends a newline.
    explanation_context: |
      A Secret looks like a ConfigMap, but values are base64 encoded and the object gets different handling: it can be encrypted at rest, it is kept out of `describe` output and, with RBAC, access to it can be restricted separately. Base64 is an encoding, not encryption: anyone who can read the Secret can decode it in one command. The protection comes from access control and encryption at rest, not from the encoding, and Secrets must never be committed to git as manifests. Using `echo` adds a trailing newline to the value, a frequent cause of "wrong password" mysteries, which is why the check compares the exact bytes.
    solution_script: |
      kubectl delete secret db-creds --ignore-not-found >/dev/null
      kubectl create secret generic db-creds --from-literal=username=app --from-file=password=/home/labuser/work/day-34/password.txt
  - id_key: consume
    title: Inject both into a pod
    points: 25
    is_stateful: true
    description: |
      Create a pod `cfg-pod` (image `nginx:1.27`) that uses the configuration without copying values into the manifest:

      - the environment variable `LOG_LEVEL` taken from the key `LOG_LEVEL` of the ConfigMap `app-config`
      - the environment variable `DB_PASSWORD` taken from the key `password` of the Secret `db-creds`
      - the ConfigMap `app-config` mounted as a volume at `/etc/app`
    verification_script: |
      #!/bin/bash
      p=$(kubectl get pod cfg-pod -o jsonpath='{.status.phase}|{.spec.containers[0].env[?(@.name=="LOG_LEVEL")].valueFrom.configMapKeyRef.name}/{.spec.containers[0].env[?(@.name=="LOG_LEVEL")].valueFrom.configMapKeyRef.key}|{.spec.containers[0].env[?(@.name=="DB_PASSWORD")].valueFrom.secretKeyRef.name}/{.spec.containers[0].env[?(@.name=="DB_PASSWORD")].valueFrom.secretKeyRef.key}|{.spec.containers[0].volumeMounts[?(@.mountPath=="/etc/app")].name}' 2>/dev/null) || { echo "pod cfg-pod not found"; exit 1; }
      IFS='|' read -r phase cm sec vm <<<"$p"
      test "$phase" = Running || { echo "cfg-pod is not Running (phase $phase)"; exit 1; }
      test "$cm" = "app-config/LOG_LEVEL" || { echo "LOG_LEVEL must come from configMapKeyRef app-config/LOG_LEVEL (got '$cm')"; exit 1; }
      test "$sec" = "db-creds/password" || { echo "DB_PASSWORD must come from secretKeyRef db-creds/password (got '$sec')"; exit 1; }
      test -n "$vm" || { echo "nothing is mounted at /etc/app"; exit 1; }
      v=$(kubectl get pod cfg-pod -o jsonpath="{.spec.volumes[?(@.name==\"$vm\")].configMap.name}")
      test "$v" = app-config || { echo "the volume mounted at /etc/app must be the ConfigMap app-config (got '$v')"; exit 1; }
    hint_context: |
      Hint 1: In the container, `env` entries have `valueFrom.configMapKeyRef` and `valueFrom.secretKeyRef`, each with `name` and `key`.
      Hint 2: A volume is declared under `spec.volumes` (`configMap: {name: app-config}`) and mounted by name under `volumeMounts`.
      Hint 3: `kubectl run cfg-pod --image=nginx:1.27 --dry-run=client -o yaml > cfg-pod.yaml`, add the three pieces, then `kubectl apply -f cfg-pod.yaml`.
    explanation_context: |
      There are two ways to hand configuration to a pod and they behave differently. Environment variables are read once when the container starts: changing the ConfigMap later changes nothing until the pod is restarted. A ConfigMap or Secret mounted as a volume becomes files (one per key) that the kubelet refreshes in place after a short delay, so an application that rereads its files sees changes without a restart (variables from `subPath` mounts never refresh). Secrets are better mounted as files than passed as variables: variables leak into crash dumps, `docker inspect`-style tooling and child processes. Here the nodes are simulated, so the check reads the pod spec.
    solution_script: |
      kubectl delete pod cfg-pod --ignore-not-found --now >/dev/null
      kubectl apply -f - <<'YAML'
      apiVersion: v1
      kind: Pod
      metadata: {name: cfg-pod}
      spec:
        containers:
        - name: app
          image: nginx:1.27
          env:
          - name: LOG_LEVEL
            valueFrom: {configMapKeyRef: {name: app-config, key: LOG_LEVEL}}
          - name: DB_PASSWORD
            valueFrom: {secretKeyRef: {name: db-creds, key: password}}
          volumeMounts: [{name: cfg, mountPath: /etc/app}]
        volumes:
        - name: cfg
          configMap: {name: app-config}
      YAML
      for i in $(seq 1 30); do [ "$(kubectl get pod cfg-pod -o jsonpath='{.status.phase}')" = Running ] && break; sleep 1; done
---

An image should be the same in development, staging and production; what changes is configuration: a log level, a database address, a password. Kubernetes keeps these in two kinds of object, **ConfigMaps** for ordinary settings and **Secrets** for sensitive values, and injects them into pods when they start. The lab nodes are simulated, so you inspect pod specs and objects through the API rather than reading files inside the container.

## ConfigMaps

A ConfigMap is a bag of key/value pairs. A value can be a one-line setting or a whole file, and there are three ways to create one:

```bash
kubectl create configmap app-config --from-literal=LOG_LEVEL=debug       # a key and value
kubectl create configmap app-config --from-file=app.properties           # key = file name
kubectl create configmap app-config --from-env-file=settings.env         # one key per line
```

In a manifest the pairs sit under `data:`. ConfigMaps are namespaced and limited to 1 MiB, and an application never has to talk to the API to read one: Kubernetes puts the values into the pod for it. For configuration that must not change after rollout, set `immutable: true`; the API server then rejects edits, and kubelets stop watching it, which is cheaper for large clusters.

[[lab-task:1]]

## Secrets

A Secret has the same shape with different treatment. Values are stored base64 encoded in `data:` (or as plain text in `stringData:`, which the API server encodes for you). The common types are `Opaque` (anything), `kubernetes.io/tls` (certificate and key), `kubernetes.io/dockerconfigjson` (registry credentials) and `kubernetes.io/basic-auth`.

```bash
kubectl create secret generic db-creds --from-literal=username=app --from-file=password=password.txt
kubectl get secret db-creds -o jsonpath='{.data.password}' | base64 -d
```

Be clear about what base64 is: an encoding so that binary values fit in YAML, not a protection. Anyone allowed to `get` the Secret reads the value. Real protection is layered: RBAC that restricts who may read secrets, encryption at rest in etcd, a secret manager or an external-secrets operator for the source of truth, and keeping manifests with real values out of git. Watch for trailing newlines: `echo password | base64` encodes the newline too.

[[lab-task:2]]

## Using them in a pod

A pod consumes a ConfigMap or Secret in two ways.

```yaml
env:
- name: LOG_LEVEL
  valueFrom: {configMapKeyRef: {name: app-config, key: LOG_LEVEL}}
- name: DB_PASSWORD
  valueFrom: {secretKeyRef: {name: db-creds, key: password}}
envFrom:
- configMapRef: {name: app-config}        # every key becomes a variable
volumes:
- name: cfg
  configMap: {name: app-config}           # every key becomes a file
```

Environment variables are fixed at container start: edit the ConfigMap and nothing happens until the pod is replaced (the standard trick is a checksum annotation on the pod template, or a `kubectl rollout restart`). Mounted volumes are refreshed by the kubelet after a delay of up to a minute or so, and applications that reread the file pick up the change. If the referenced ConfigMap or Secret does not exist the pod cannot start (`CreateContainerConfigError`), unless the reference is marked `optional: true`. Prefer files for secrets: environment variables are easy to leak through logs and process listings.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d34-q1", "type": "mcq",
    "prompt": "You edit a ConfigMap that a running pod reads through an environment variable. What does the application see?",
    "options": [
      {"id": "a", "text": "The old value until the pod is restarted or replaced"},
      {"id": "b", "text": "The new value within a few seconds"},
      {"id": "c", "text": "The pod is restarted automatically"},
      {"id": "d", "text": "The edit is rejected while pods use the ConfigMap"}
    ],
    "correct": "a",
    "explanation": "Environment variables are copied into the container when it starts. Only mounted files are refreshed in place." },
  { "id": "d34-q2", "type": "mcq",
    "prompt": "A colleague says Secrets are safe to commit to git because the values are base64 encoded. What is wrong with that?",
    "options": [
      {"id": "a", "text": "Base64 is reversible by anyone in one command; it is an encoding, not encryption"},
      {"id": "b", "text": "Git cannot store base64"},
      {"id": "c", "text": "Secrets are deleted when committed"},
      {"id": "d", "text": "Nothing, base64 is a strong cipher"}
    ],
    "correct": "a",
    "explanation": "Anyone who can read the manifest can decode the value. Keep real values out of git and use access control, encryption at rest and a secret manager." }
] }
```
