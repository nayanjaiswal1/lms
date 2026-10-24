---
kind: lesson
id_key: 100-days/day-44/lesson
course: 100-days-of-devops
section: day-44-kustomize
section_title: "Day 44: Kustomize"
section_position: 52
title: "Day 44: Kustomize bases, overlays and generated config"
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
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    for n in d44-dev d44-prod; do kubectl create namespace $n --dry-run=client -o yaml | kubectl apply -f - >/dev/null; done
    cd /home/labuser/work
    if [ ! -d base ]; then
      mkdir -p base overlays/dev overlays/prod
      cat > base/deployment.yaml <<'EOF'
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: web
    spec:
      replicas: 2
      selector:
        matchLabels: {app: web}
      template:
        metadata:
          labels: {app: web}
        spec:
          containers:
          - name: web
            image: nginx:1.25
            volumeMounts:
            - {name: config, mountPath: /etc/app}
          volumes:
          - name: config
            configMap: {name: app-config, optional: true}
    EOF
      cat > base/service.yaml <<'EOF'
    apiVersion: v1
    kind: Service
    metadata:
      name: web
    spec:
      selector: {app: web}
      ports:
      - {port: 80}
    EOF
      cat > base/kustomization.yaml <<'EOF'
    resources:
    - deployment.yaml
    - service.yaml
    EOF
    fi
  tasks:
  - id_key: dev-overlay
    title: Build the dev overlay
    points: 34
    is_stateful: true
    description: |
      `base/` holds a plain Deployment and Service called `web` (2 replicas, `nginx:1.25`). Do not edit the base. Create `overlays/dev/kustomization.yaml` that builds on it and changes:

      - the namespace to `d44-dev`
      - every name gets the prefix `dev-`
      - the Deployment runs 1 replica
      - every object gets the label `env: dev` (a plain label on the objects, not in the selectors)

      Apply it with `kubectl apply -k overlays/dev`.
    verification_script: |
      cd /home/labuser/work
      k=overlays/dev/kustomization.yaml
      [ -f $k ] && grep -q '\.\./\.\./base' $k || { echo "overlays/dev/kustomization.yaml must list ../../base under resources"; exit 1; }
      grep -Eq 'kind: *(Deployment|Service)' $k && { echo "the overlay must not copy the base manifests"; exit 1; }
      d=$(kubectl get deploy dev-web -n d44-dev -o jsonpath='{.spec.replicas} {.metadata.labels.env} {.spec.selector.matchLabels.app}' 2>/dev/null) || { echo "deployment dev-web not found in namespace d44-dev"; exit 1; }
      [ "$d" = "1 dev web" ] || { echo "dev-web must have 1 replica, label env=dev and keep the selector app=web, found: $d"; exit 1; }
      kubectl get svc dev-web -n d44-dev -o jsonpath='{.metadata.labels.env}' 2>/dev/null | grep -qx dev || { echo "service dev-web with label env=dev not found"; exit 1; }
    hint_context: |
      Hint 1: An overlay is a directory with its own `kustomization.yaml` whose `resources:` points at the base directory (`../../base`). `kubectl kustomize overlays/dev` prints what it builds.
      Hint 2: Transformers are top-level keys: `namespace`, `namePrefix`, `replicas` (a list of `{name, count}`) and `labels` (a list of `pairs`).
      Hint 3: `labels: [{pairs: {env: dev}}]` adds labels to the objects only. The older `commonLabels` also rewrites selectors, which you do not want here. Apply with `kubectl apply -k overlays/dev`.
    explanation_context: |
      Kustomize builds manifests from a base plus overlays, with no templating language: the base is valid YAML on its own, and each overlay says what is different in one environment. Transformers rewrite fields everywhere they apply (namespace, name prefix, labels, replicas, images) and also keep references consistent, for example a Service still points at the renamed Deployment's pods. `kubectl` carries the engine, so `kubectl apply -k` needs nothing extra installed. The check reads the overlay file (it must build on the base) and the live objects.
    solution_script: |
      cd /home/labuser/work
      cat > overlays/dev/kustomization.yaml <<'EOF'
      resources:
      - ../../base
      namespace: d44-dev
      namePrefix: dev-
      replicas:
      - {name: web, count: 1}
      labels:
      - pairs: {env: dev}
      EOF
      kubectl apply -k overlays/dev >/dev/null
  - id_key: prod-overlay
    title: Build the prod overlay with an image and a patch
    points: 33
    is_stateful: true
    description: |
      Create `overlays/prod/kustomization.yaml` for namespace `d44-prod` with the name prefix `prod-` and 4 replicas. Production also:

      - uses the image tag `1.27` (set it with the `images:` transformer, do not edit the base)
      - gets resource limits through a **patch** (a strategic merge patch in `overlays/prod/limits.yaml`): `cpu: 500m` and `memory: 256Mi` on the `web` container

      Apply it with `kubectl apply -k overlays/prod`. The base must stay unchanged.
    verification_script: |
      cd /home/labuser/work
      k=overlays/prod/kustomization.yaml
      [ -f $k ] && grep -q '\.\./\.\./base' $k || { echo "overlays/prod/kustomization.yaml must list ../../base"; exit 1; }
      grep -Eq '^images:' $k || { echo "set the tag with the images: transformer"; exit 1; }
      grep -Eq '^(patches|patchesStrategicMerge):' $k || { echo "add the limits through a patch"; exit 1; }
      grep -q 'nginx:1.25' base/deployment.yaml && grep -q 'replicas: 2' base/deployment.yaml || { echo "the base must stay unchanged"; exit 1; }
      d=$(kubectl get deploy prod-web -n d44-prod -o jsonpath='{.spec.replicas} {.spec.template.spec.containers[0].image} {.spec.template.spec.containers[0].resources.limits.cpu} {.spec.template.spec.containers[0].resources.limits.memory}' 2>/dev/null) || { echo "deployment prod-web not found in namespace d44-prod"; exit 1; }
      [ "$d" = "4 nginx:1.27 500m 256Mi" ] || { echo "prod-web must have 4 replicas, nginx:1.27 and limits 500m/256Mi, found: $d"; exit 1; }
    hint_context: |
      Hint 1: Start like the dev overlay (`resources`, `namespace`, `namePrefix`, `replicas`), then add `images:` and `patches:`.
      Hint 2: `images: [{name: nginx, newTag: "1.27"}]` matches the image by its name. A patch file is a partial manifest with the same kind and name as the target (`web`, the name in the base) and only the fields to change.
      Hint 3: limits.yaml: `apiVersion: apps/v1`, `kind: Deployment`, `metadata: {name: web}`, `spec: {template: {spec: {containers: [{name: web, resources: {limits: {cpu: 500m, memory: 256Mi}}}]}}}`. In the kustomization: `patches: [{path: limits.yaml}]`.
    explanation_context: |
      Two ways to change something: transformers for the common cases (the tag is the typical one, so CI can run `kustomize edit set image` and nothing else), and patches for everything else. A strategic merge patch is matched to its target by kind and name and merged field by field; lists such as `containers` merge by `name`, which is why the patch names the container. Patches are applied to the base names, before the prefix is added. Keeping environment differences in small overlay files means a review of a production change is a review of a few lines.
    solution_script: |
      cd /home/labuser/work
      cat > overlays/prod/limits.yaml <<'EOF'
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: web
      spec:
        template:
          spec:
            containers:
            - name: web
              resources:
                limits: {cpu: 500m, memory: 256Mi}
      EOF
      cat > overlays/prod/kustomization.yaml <<'EOF'
      resources:
      - ../../base
      namespace: d44-prod
      namePrefix: prod-
      replicas:
      - {name: web, count: 4}
      images:
      - {name: nginx, newTag: "1.27"}
      patches:
      - path: limits.yaml
      EOF
      kubectl apply -k overlays/prod >/dev/null
  - id_key: config-generator
    title: Generate a ConfigMap whose change rolls the pods
    points: 33
    is_stateful: true
    description: |
      The base Deployment mounts a ConfigMap named `app-config`. Generate it in the prod overlay from a file instead of writing a manifest:

      1. Create `overlays/prod/app.properties` with the two lines `LOG_LEVEL=warn` and `MAX_CONN=50`, add a `configMapGenerator` named `app-config` that reads it, and apply the overlay.
      2. Change `MAX_CONN` to `80` in the file and apply again.

      The Deployment must end up using the newest generated ConfigMap (the name has a hash suffix), and the two generated versions must both exist.
    verification_script: |
      cd /home/labuser/work
      grep -q 'configMapGenerator' overlays/prod/kustomization.yaml 2>/dev/null || { echo "overlays/prod/kustomization.yaml needs a configMapGenerator"; exit 1; }
      used=$(kubectl get deploy prod-web -n d44-prod -o jsonpath='{.spec.template.spec.volumes[?(@.name=="config")].configMap.name}' 2>/dev/null)
      echo "$used" | grep -Eq '^prod-app-config-[a-z0-9]{6,12}$' || { echo "the deployment must mount the generated ConfigMap (name with hash suffix), found: '$used'"; exit 1; }
      data=$(kubectl get cm "$used" -n d44-prod -o jsonpath='{.data.app\.properties}' 2>/dev/null)
      echo "$data" | grep -qx 'LOG_LEVEL=warn' && echo "$data" | grep -qx 'MAX_CONN=80' || { echo "the ConfigMap in use must contain LOG_LEVEL=warn and MAX_CONN=80, found: $data"; exit 1; }
      n=$(kubectl get cm -n d44-prod -o name | grep -c 'configmap/prod-app-config-')
      [ "$n" -ge 2 ] || { echo "found $n generated ConfigMaps; applying twice with a changed file leaves two versions"; exit 1; }
    hint_context: |
      Hint 1: In `overlays/prod/kustomization.yaml` add `configMapGenerator: [{name: app-config, files: [app.properties]}]`. The generated name is `prod-app-config-<hash>`.
      Hint 2: Kustomize rewrites the reference in the Deployment (`configMap.name: app-config`) to the generated name automatically, so you do not touch the base.
      Hint 3: Write the file, `kubectl apply -k overlays/prod`, change MAX_CONN to 80, apply again, then `kubectl get cm -n d44-prod` shows two versions and the Deployment points at the newer one.
    explanation_context: |
      A generated ConfigMap gets a suffix computed from its content. Change the file and the name changes, so the Deployment's pod template changes too, and the normal rolling update replaces the pods: configuration changes roll out the same way and can be rolled back the same way as code. With a fixed ConfigMap name, pods keep running with the old values until someone restarts them. Old versions stay in the cluster until pruned (`kubectl apply -k --prune` with a label, or a clean-up job). The same generator exists for Secrets.
    solution_script: |
      cd /home/labuser/work
      grep -q configMapGenerator overlays/prod/kustomization.yaml || cat >> overlays/prod/kustomization.yaml <<'EOF'
      configMapGenerator:
      - name: app-config
        files:
        - app.properties
      EOF
      printf 'LOG_LEVEL=warn\nMAX_CONN=50\n' > overlays/prod/app.properties
      kubectl apply -k overlays/prod >/dev/null
      printf 'LOG_LEVEL=warn\nMAX_CONN=80\n' > overlays/prod/app.properties
      kubectl apply -k overlays/prod >/dev/null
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
