---
kind: lesson
stable_key: 100-days/day-34/lesson
course: 100-days-of-devops
section: day-34-configmaps-secrets
section_title: 'Day 34: ConfigMaps and Secrets'
section_position: 40
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 34: Configuration and secrets without rebuilding the image'
estimated_minutes: 50
source:
  - original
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
