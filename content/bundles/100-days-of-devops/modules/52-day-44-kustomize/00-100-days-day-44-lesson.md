---
kind: lesson
stable_key: 100-days/day-44/lesson
course: 100-days-of-devops
section: day-44-kustomize
section_title: 'Day 44: Kustomize'
section_position: 52
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 44: Kustomize bases, overlays and generated config'
estimated_minutes: 50
source:
  - original
---

The same application runs in several environments, and the environments differ in small, predictable ways: replicas, image tags, limits, hostnames. Copying the manifests per environment drifts apart; templating them (Helm) puts logic in YAML. **Kustomize** takes a third path: keep one plain, valid **base**, and describe each environment as an **overlay** that patches it. It is built into `kubectl` (`kubectl kustomize` renders, `kubectl apply -k` applies), so there is nothing to install.

## Base and overlays

A kustomization is a directory with a `kustomization.yaml`. The base lists the manifests; an overlay lists the base as a resource and adds transformations. Overlays can stack (a region on top of an environment).

```
base/            deployment.yaml  service.yaml  kustomization.yaml
overlays/dev/    kustomization.yaml
overlays/prod/   kustomization.yaml  limits.yaml
```

```yaml
# overlays/dev/kustomization.yaml
resources:
- ../../base
namespace: d44-dev
namePrefix: dev-
replicas:
- {name: web, count: 1}
labels:
- pairs: {env: dev}
```

`kubectl kustomize overlays/dev` prints the result, which makes review easy: read the diff between two renders. The namespace transformer sets the namespace on the objects but does not create it, and the name prefix updates references (a Service still finds its pods; a Deployment's mounted ConfigMap follows the rename).

[[lab-task:1]]

## Images and patches

The tag is the value that changes most, so it has its own transformer: `images: [{name: nginx, newTag: "1.27"}]` (also `newName` for a mirror registry and `digest`). Everything else goes through **patches**. A strategic merge patch is a partial manifest matched by kind and name; lists with a merge key (containers by `name`) merge element by element. A JSON 6902 patch (`op`, `path`, `value`) is the precise tool for what a merge cannot express, such as removing a field.

```yaml
images:
- {name: nginx, newTag: "1.27"}
patches:
- path: limits.yaml            # strategic merge, target taken from the patch itself
- target: {kind: Deployment, name: web}
  patch: |-
    - op: replace
      path: /spec/replicas
      value: 5
```

Patches apply to the names in the base (before the prefix), so write `web`, not `prod-web`. When a build behaves strangely, render it and read the output instead of guessing.

[[lab-task:2]]

## Generators and rollouts

Instead of a ConfigMap manifest, a **generator** builds one from literals or files and appends a hash of the content to its name. References in the base are rewritten to the generated name.

```yaml
configMapGenerator:
- name: app-config
  files: [app.properties]
```

Editing the file changes the hash, which changes the pod template, which triggers a rolling update: configuration is versioned and rolled out like code. The price is that old ConfigMaps accumulate, so prune them in CI. Set `generatorOptions: {disableNameSuffixHash: true}` only when something outside the cluster needs a fixed name and you accept that pods do not restart by themselves.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d44-q1", "type": "mcq",
    "prompt": "Why does a configMapGenerator add a hash to the ConfigMap name?",
    "options": [
      {"id": "a", "text": "A content change produces a new name, which changes the pod template and triggers a rolling update with the new configuration"},
      {"id": "b", "text": "To make names unique across namespaces"},
      {"id": "c", "text": "Kubernetes requires a suffix on generated objects"},
      {"id": "d", "text": "To encrypt the data"}
    ],
    "correct": "a",
    "explanation": "Pods do not re-read a mounted ConfigMap's name. A new name in the pod spec is a normal change, so the rollout machinery (and rollback) applies." },
  { "id": "d44-q2", "type": "mcq",
    "prompt": "You need the production image tag to change on every release without touching the base. What is the simplest overlay change?",
    "options": [
      {"id": "a", "text": "Update the images: entry (newTag) in the overlay, which CI can do with kustomize edit set image"},
      {"id": "b", "text": "Edit the Deployment in the base for each release"},
      {"id": "c", "text": "Write a JSON patch that replaces the whole container list"},
      {"id": "d", "text": "Copy the base into a new directory per release"}
    ],
    "correct": "a",
    "explanation": "The images transformer matches the image by name and rewrites it everywhere, so the base stays environment-neutral and a release is a one-line change." }
] }
```
