---
kind: lesson
id_key: 100-days/day-89/lesson
course: 100-days-of-devops
section: day-89-policy-as-code
section_title: "Day 89: Policy as code"
section_position: 106
title: "Day 89: Write, test and parameterise policies with Rego and conftest"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sec:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-89
    mkdir -p "$D/policy" "$D/manifests" "$D/data"
    if [ ! -e "$D/.seeded" ]; then
      mk() { cat > "$D/manifests/$1.yaml"; }
      mk good-api <<'EOT'
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: api}
    spec:
      replicas: 2
      selector: {matchLabels: {app: api}}
      template:
        metadata: {labels: {app: api}}
        spec:
          containers:
          - name: api
            image: registry.example.test/shop/api:1.4.2
            resources:
              limits: {cpu: 500m, memory: 256Mi}
    EOT
      mk bad-latest <<'EOT'
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: web}
    spec:
      replicas: 1
      selector: {matchLabels: {app: web}}
      template:
        metadata: {labels: {app: web}}
        spec:
          containers:
          - name: web
            image: nginx:latest
    EOT
      mk bad-pod <<'EOT'
    apiVersion: v1
    kind: Pod
    metadata: {name: debug}
    spec:
      initContainers:
      - name: wait
        image: busybox
      containers:
      - name: shell
        image: docker.io/library/alpine:3.20
        resources:
          requests: {cpu: 100m}
    EOT
      printf '{\n  "registries": {\n    "allowed": ["registry.example.test/"]\n  }\n}\n' > "$D/data/registries.json"
      cat > "$D/README.txt" <<'EOT'
    Day 89: policy as code. Policies are Rego files in policy/ (package main), run
    against the YAML in manifests/ with conftest:
      conftest test policy-flags manifests/*.yaml      (see: conftest test --help)
    Unit tests run with: opa test policy/
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: deny-latest
    title: Reject unpinned container images
    points: 30
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-89/policy/images.rego` (package `main`) so that `conftest` rejects a Kubernetes manifest when any container uses an image that is neither tagged with a version nor pinned by digest. That means: no tag, the tag `latest`, in `containers` or in `initContainers`, for Deployments, StatefulSets, DaemonSets and bare Pods.

      Careful with registry host ports: `localhost:5000/app` has a colon but no tag. Images like `nginx:1.27`, `registry.example.test:5000/app:v2` and `nginx@sha256:...` are fine. Try it on the examples in `manifests/`.
    verification_script: |
      D=/home/labuser/work/day-89
      P="$D/policy/images.rego"
      [ -s "$P" ] || { echo "policy/images.rego not found"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; mkdir "$T/c"; FAILS=0
      # dep NAME IMAGE [LIMITS=full|mem|none|req] : write a Deployment to $T/c/NAME.yaml
      dep() {
        local lim='        resources:
                limits: {cpu: 500m, memory: 256Mi}'
        case "${3:-full}" in
          mem)  lim='        resources:
                limits: {memory: 256Mi}' ;;
          req)  lim='        resources:
                requests: {cpu: 100m, memory: 64Mi}' ;;
          none) lim='' ;;
        esac
        cat > "$T/c/$1.yaml" <<EOT
      apiVersion: apps/v1
      kind: Deployment
      metadata: {name: $1}
      spec:
        replicas: 1
        selector: {matchLabels: {app: $1}}
        template:
          metadata: {labels: {app: $1}}
          spec:
            containers:
            - name: main
              image: $2
      $lim
      EOT
      }
      init() { # NAME INIT_IMAGE : Deployment with a good main container and an initContainer
        dep "$1" registry.example.test/app:1.0
        sed -i "s|^      containers:|      initContainers:\n      - name: init\n        image: $2\n        resources:\n          limits: {cpu: 100m, memory: 64Mi}\n      containers:|" "$T/c/$1.yaml"
      }
      pod() { # NAME IMAGE
        cat > "$T/c/$1.yaml" <<EOT
      apiVersion: v1
      kind: Pod
      metadata: {name: $1}
      spec:
        containers:
        - name: main
          image: $2
          resources:
            limits: {cpu: 500m, memory: 256Mi}
      EOT
      }
      # expect FILE bad|good : run conftest with the given policy/data args (CT) and compare
      expect() {
        conftest test --no-color $CT "$T/c/$1.yaml" >/dev/null 2>&1; rc=$?
        if [ "$2" = bad ] && [ $rc -eq 0 ]; then echo "policy should REJECT $1 ($DESC_$1)"; FAILS=1; fi
        if [ "$2" = good ] && [ $rc -ne 0 ]; then echo "policy should ACCEPT $1 ($DESC_$1)"; FAILS=1; fi
      }
      # diffrun STUDENT_POLICY_FILES REF_POLICY [DATA_DIR] : compare accept/reject of every file in $T/c
      diffrun() {
        local sp="$1" rp="$2" dd="${3:-}" extra=""
        [ -n "$dd" ] && extra="--data $dd"
        opa check "$sp" >"$T/chk" 2>&1 || { echo "your policy does not compile:"; head -4 "$T/chk"; FAILS=1; return; }
        for f in "$T"/c/*.yaml; do
          conftest test --no-color -p "$rp" $extra "$f" >/dev/null 2>&1; r=$?
          conftest test --no-color -p "$sp" $extra "$f" >"$T/o" 2>&1; s=$?
          [ "$r" -ne 0 ] && r=1; [ "$s" -ne 0 ] && s=1
          if [ "$r" -ne "$s" ]; then
            [ "$r" = 1 ] && echo "policy should REJECT $(basename "$f") ($(sed -n 1p "$T/d_$(basename "$f" .yaml)" 2>/dev/null))" || echo "policy should ACCEPT $(basename "$f") ($(sed -n 1p "$T/d_$(basename "$f" .yaml)" 2>/dev/null))"
            FAILS=1
          fi
        done
      }
      cat > "$T/ref.rego" <<'REF'
      package main
      import rego.v1

      pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
      pod_spec := input.spec if input.kind == "Pod"

      containers contains c if some c in pod_spec.containers
      containers contains c if some c in pod_spec.initContainers

      good_image(image) if contains(image, "@sha256:")
      good_image(image) if {
      	parts := split(image, "/")
      	last := parts[count(parts) - 1]
      	contains(last, ":")
      	not endswith(last, ":latest")
      }

      deny contains msg if {
      	some c in containers
      	not good_image(c.image)
      	msg := sprintf("%s: image %q needs a version tag or digest, not latest", [input.metadata.name, c.image])
      }
      REF
      Z=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
      dep untagged nginx; echo "image without a tag" > "$T/d_untagged"
      dep latest nginx:latest; echo "the latest tag" > "$T/d_latest"
      dep tagged nginx:1.27; dep portreg registry.example.test:5000/app:v2; echo "a registry with a port and a tag" > "$T/d_portreg"
      dep portlatest localhost:5000/app:latest; echo "latest on a registry with a port" > "$T/d_portlatest"
      dep portbare localhost:5000/app; echo "a registry with a port but no tag" > "$T/d_portbare"
      dep digest nginx@sha256:$Z; echo "pinned by digest" > "$T/d_digest"
      dep tagdigest nginx:1.27@sha256:$Z
      init initbad busybox; echo "an initContainer without a tag" > "$T/d_initbad"
      init initgood busybox:1.36
      pod podlatest redis:latest; echo "a bare Pod with latest" > "$T/d_podlatest"
      pod podgood redis:7
      diffrun "$P" "$T/ref.rego"
      exit $FAILS
    hint_context: |
      Hint 1: `conftest test -p policy/images.rego manifests/*.yaml`. A policy file starts with `package main` and `import rego.v1`; each `deny contains msg if { ... }` rule adds a message, and any message makes the file fail.
      Hint 2: Collect the containers first: the pod spec is `input.spec.template.spec` for a Deployment and `input.spec` for a Pod. `sprintf` builds the message. Split the image on `/` and look at the last part for the tag, so a host port is not mistaken for a tag.
      Hint 3: A digest contains `@sha256:`. Otherwise the last path segment must contain `:` and must not end with `:latest`. Deny any container for which neither is true.
    explanation_context: |
      Policy as code turns a review checklist into a program that runs on every change. Rego is declarative: you state what is not allowed and the engine evaluates all the rules against the input document. conftest feeds it your YAML. Rules like this belong in CI (the pull request fails) and, for the cluster itself, in an admission controller such as OPA Gatekeeper or Kyverno, which runs the same kind of rule on every create request. A tag such as `latest` is mutable, so the same manifest can run different code tomorrow; a digest cannot change.
    solution_script: |
      cat > /home/labuser/work/day-89/policy/images.rego <<'EOT'
      package main
      import rego.v1

      pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
      pod_spec := input.spec if input.kind == "Pod"

      containers contains c if some c in pod_spec.containers
      containers contains c if some c in pod_spec.initContainers

      good_image(image) if contains(image, "@sha256:")
      good_image(image) if {
      	parts := split(image, "/")
      	last := parts[count(parts) - 1]
      	contains(last, ":")
      	not endswith(last, ":latest")
      }

      deny contains msg if {
      	some c in containers
      	not good_image(c.image)
      	msg := sprintf("%s: image %q needs a version tag or digest, not latest", [input.metadata.name, c.image])
      }
      EOT
  - id_key: limits-tests
    title: Require resource limits, with unit tests
    points: 35
    is_stateful: true
    description: |
      Write `policy/resources.rego` (package `main`): deny any container, including init containers and containers of bare Pods, that does not set both `resources.limits.cpu` and `resources.limits.memory`.

      Then write `policy/resources_test.rego` with at least 5 unit tests (`opa test policy/resources.rego policy/resources_test.rego`). The check runs your tests against the correct policy and against five broken policies (denies nothing, denies everything, forgets memory, ignores init containers, ignores bare Pods). Your tests must fail on every broken one.

      Tests should use `with input as ...` and compare counts (`count(deny) > 0`), not message text.
    verification_script: |
      D=/home/labuser/work/day-89
      P="$D/policy/resources.rego"; PT="$D/policy/resources_test.rego"
      [ -s "$P" ] || { echo "policy/resources.rego not found"; exit 1; }
      [ -s "$PT" ] || { echo "policy/resources_test.rego not found"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; mkdir "$T/c"; FAILS=0
      # dep NAME IMAGE [LIMITS=full|mem|none|req] : write a Deployment to $T/c/NAME.yaml
      dep() {
        local lim='        resources:
                limits: {cpu: 500m, memory: 256Mi}'
        case "${3:-full}" in
          mem)  lim='        resources:
                limits: {memory: 256Mi}' ;;
          req)  lim='        resources:
                requests: {cpu: 100m, memory: 64Mi}' ;;
          none) lim='' ;;
        esac
        cat > "$T/c/$1.yaml" <<EOT
      apiVersion: apps/v1
      kind: Deployment
      metadata: {name: $1}
      spec:
        replicas: 1
        selector: {matchLabels: {app: $1}}
        template:
          metadata: {labels: {app: $1}}
          spec:
            containers:
            - name: main
              image: $2
      $lim
      EOT
      }
      init() { # NAME INIT_IMAGE : Deployment with a good main container and an initContainer
        dep "$1" registry.example.test/app:1.0
        sed -i "s|^      containers:|      initContainers:\n      - name: init\n        image: $2\n        resources:\n          limits: {cpu: 100m, memory: 64Mi}\n      containers:|" "$T/c/$1.yaml"
      }
      pod() { # NAME IMAGE
        cat > "$T/c/$1.yaml" <<EOT
      apiVersion: v1
      kind: Pod
      metadata: {name: $1}
      spec:
        containers:
        - name: main
          image: $2
          resources:
            limits: {cpu: 500m, memory: 256Mi}
      EOT
      }
      # expect FILE bad|good : run conftest with the given policy/data args (CT) and compare
      expect() {
        conftest test --no-color $CT "$T/c/$1.yaml" >/dev/null 2>&1; rc=$?
        if [ "$2" = bad ] && [ $rc -eq 0 ]; then echo "policy should REJECT $1 ($DESC_$1)"; FAILS=1; fi
        if [ "$2" = good ] && [ $rc -ne 0 ]; then echo "policy should ACCEPT $1 ($DESC_$1)"; FAILS=1; fi
      }
      # diffrun STUDENT_POLICY_FILES REF_POLICY [DATA_DIR] : compare accept/reject of every file in $T/c
      diffrun() {
        local sp="$1" rp="$2" dd="${3:-}" extra=""
        [ -n "$dd" ] && extra="--data $dd"
        opa check "$sp" >"$T/chk" 2>&1 || { echo "your policy does not compile:"; head -4 "$T/chk"; FAILS=1; return; }
        for f in "$T"/c/*.yaml; do
          conftest test --no-color -p "$rp" $extra "$f" >/dev/null 2>&1; r=$?
          conftest test --no-color -p "$sp" $extra "$f" >"$T/o" 2>&1; s=$?
          [ "$r" -ne 0 ] && r=1; [ "$s" -ne 0 ] && s=1
          if [ "$r" -ne "$s" ]; then
            [ "$r" = 1 ] && echo "policy should REJECT $(basename "$f") ($(sed -n 1p "$T/d_$(basename "$f" .yaml)" 2>/dev/null))" || echo "policy should ACCEPT $(basename "$f") ($(sed -n 1p "$T/d_$(basename "$f" .yaml)" 2>/dev/null))"
            FAILS=1
          fi
        done
      }
      cat > "$T/ref.rego" <<'REF'
      package main
      import rego.v1

      pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
      pod_spec := input.spec if input.kind == "Pod"

      containers contains c if some c in pod_spec.containers
      containers contains c if some c in pod_spec.initContainers

      deny contains msg if {
      	some c in containers
      	some res in ["cpu", "memory"]
      	not c.resources.limits[res]
      	msg := sprintf("%s: container %s has no %s limit", [input.metadata.name, c.name, res])
      }
      REF
      mkdir -p "$T/m"
      H='package main
      import rego.v1
      '
      printf '%sdeny := set()\n' "$H" > "$T/m/m1.rego"
      printf '%sdeny contains "always" if true\n' "$H" > "$T/m/m2.rego"
      sed 's/some res in \["cpu", "memory"\]/some res in ["cpu"]/' "$T/ref.rego" > "$T/m/m3.rego"
      grep -v 'initContainers' "$T/ref.rego" > "$T/m/m4.rego"
      sed -e 's/^pod_spec := input.spec if input.kind == "Pod"$//' "$T/ref.rego" > "$T/m/m5.rego"
      # 1. the tests pass against the student's policy and there are enough of them
      opa test "$P" "$PT" >"$T/ot" 2>&1 || { echo "opa test fails on your own policy:"; head -6 "$T/ot"; exit 1; }
      n=$(grep -c '^test_' "$PT"); [ "$n" -ge 5 ] || { echo "write at least 5 tests (found $n)"; exit 1; }
      # 2. the policy behaves like the reference
      dep full registry.example.test/app:1; echo "all limits present" > "$T/d_full"
      dep mem registry.example.test/app:1 mem; echo "memory limit but no cpu limit" > "$T/d_mem"
      dep req registry.example.test/app:1 req; echo "requests but no limits" > "$T/d_req"
      dep none registry.example.test/app:1 none; echo "no resources at all" > "$T/d_none"
      dep initnolim2 registry.example.test/app:1; sed -i 's|^      containers:|      initContainers:\n      - name: init\n        image: x:1\n      containers:|' "$T/c/initnolim2.yaml"; echo "an initContainer without limits" > "$T/d_initnolim2"
      pod podok y:1; pod podnolim y:1; sed -i '/resources:/,$d' "$T/c/podnolim.yaml"; echo "a Pod without limits" > "$T/d_podnolim"
      diffrun "$P" "$T/ref.rego"
      [ $FAILS -eq 0 ] || exit 1
      # 3. the tests are good enough to catch broken policies
      opa test "$T/ref.rego" "$PT" >"$T/ot" 2>&1 || { echo "your tests fail against a correct policy (do they depend on your message text? check counts, not wording):"; head -6 "$T/ot"; exit 1; }
      for m in 1 2 3 4 5; do
        if opa test "$T/m/m$m.rego" "$PT" >/dev/null 2>&1; then
          case $m in 1) w="a policy that denies nothing";; 2) w="a policy that denies everything";; 3) w="a policy that forgets the memory limit";; 4) w="a policy that ignores initContainers";; 5) w="a policy that ignores bare Pods";; esac
          echo "your tests still pass against $w: add a test that catches it"; exit 1
        fi
      done
    hint_context: |
      Hint 1: A test is a rule named `test_something` in the same package. `count(deny) > 0 with input as {...}` evaluates `deny` against a made-up input.
      Hint 2: Build one valid Deployment as a base document and derive the bad ones with `json.patch(ok, [{"op": "remove", "path": "/spec/template/spec/containers/0/resources/limits/memory"}])`.
      Hint 3: Write one test per case: all limits present (allowed); memory missing; cpu missing; no resources; an init container without limits; a bare Pod without limits.
    explanation_context: |
      A policy is code, so it needs tests. Without them a rule that silently stopped matching looks exactly like a rule that passes. Good policy tests describe behaviour (this input is denied, that one is allowed) and are measured by whether they catch mistakes, which is what the broken-policy check imitates (mutation testing). Limits matter because a container without a memory limit can take down its node, and a missing CPU limit lets one workload starve its neighbours.
    solution_script: |
      D=/home/labuser/work/day-89/policy
      cat > "$D/resources.rego" <<'EOT'
      package main
      import rego.v1

      pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
      pod_spec := input.spec if input.kind == "Pod"

      containers contains c if some c in pod_spec.containers
      containers contains c if some c in pod_spec.initContainers

      deny contains msg if {
      	some c in containers
      	some res in ["cpu", "memory"]
      	not c.resources.limits[res]
      	msg := sprintf("%s: container %s has no %s limit", [input.metadata.name, c.name, res])
      }
      EOT
      cat > "$D/resources_test.rego" <<'EOT'
      package main
      import rego.v1

      ok := {"kind": "Deployment", "metadata": {"name": "t"}, "spec": {"template": {"spec": {"containers": [{"name": "c", "image": "x:1", "resources": {"limits": {"cpu": "1", "memory": "1Gi"}}}]}}}}

      test_complete_is_allowed if count(deny) == 0 with input as ok

      test_missing_memory_is_denied if {
      	i := json.patch(ok, [{"op": "remove", "path": "/spec/template/spec/containers/0/resources/limits/memory"}])
      	count(deny) > 0 with input as i
      }

      test_missing_cpu_is_denied if {
      	i := json.patch(ok, [{"op": "remove", "path": "/spec/template/spec/containers/0/resources/limits/cpu"}])
      	count(deny) > 0 with input as i
      }

      test_no_resources_is_denied if {
      	i := json.patch(ok, [{"op": "remove", "path": "/spec/template/spec/containers/0/resources"}])
      	count(deny) > 0 with input as i
      }

      test_init_container_without_limits_is_denied if {
      	i := json.patch(ok, [{"op": "add", "path": "/spec/template/spec/initContainers", "value": [{"name": "i", "image": "x:1"}]}])
      	count(deny) > 0 with input as i
      }

      test_bare_pod_without_limits_is_denied if {
      	pod := {"kind": "Pod", "metadata": {"name": "p"}, "spec": {"containers": [{"name": "c", "image": "x:1"}]}}
      	count(deny) > 0 with input as pod
      }
      EOT
  - id_key: registry-data
    title: Take the allowed registries from data
    points: 35
    is_stateful: true
    description: |
      Write `policy/registries.rego` (package `main`) that denies any container image (containers and init containers, Deployments and Pods) that does not start with one of the prefixes in `data.registries.allowed`. The list lives in `data/registries.json`, and conftest loads it with `--data data`.

      The check swaps in different data files and expects your policy to follow them, so the list must not be written in the policy itself. A look-alike host such as `registry.example.test.evil.io/app` must not pass when the allowed prefix is `registry.example.test/`.
    verification_script: |
      D=/home/labuser/work/day-89
      P="$D/policy/registries.rego"
      [ -s "$P" ] || { echo "policy/registries.rego not found"; exit 1; }
      grep -q 'data\.' "$P" || { echo "the allowed registries must come from data (data.registries...), not be written into the policy"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; mkdir "$T/c" "$T/dA" "$T/dB" "$T/dC"; FAILS=0
      # dep NAME IMAGE [LIMITS=full|mem|none|req] : write a Deployment to $T/c/NAME.yaml
      dep() {
        local lim='        resources:
                limits: {cpu: 500m, memory: 256Mi}'
        case "${3:-full}" in
          mem)  lim='        resources:
                limits: {memory: 256Mi}' ;;
          req)  lim='        resources:
                requests: {cpu: 100m, memory: 64Mi}' ;;
          none) lim='' ;;
        esac
        cat > "$T/c/$1.yaml" <<EOT
      apiVersion: apps/v1
      kind: Deployment
      metadata: {name: $1}
      spec:
        replicas: 1
        selector: {matchLabels: {app: $1}}
        template:
          metadata: {labels: {app: $1}}
          spec:
            containers:
            - name: main
              image: $2
      $lim
      EOT
      }
      init() { # NAME INIT_IMAGE : Deployment with a good main container and an initContainer
        dep "$1" registry.example.test/app:1.0
        sed -i "s|^      containers:|      initContainers:\n      - name: init\n        image: $2\n        resources:\n          limits: {cpu: 100m, memory: 64Mi}\n      containers:|" "$T/c/$1.yaml"
      }
      pod() { # NAME IMAGE
        cat > "$T/c/$1.yaml" <<EOT
      apiVersion: v1
      kind: Pod
      metadata: {name: $1}
      spec:
        containers:
        - name: main
          image: $2
          resources:
            limits: {cpu: 500m, memory: 256Mi}
      EOT
      }
      # expect FILE bad|good : run conftest with the given policy/data args (CT) and compare
      expect() {
        conftest test --no-color $CT "$T/c/$1.yaml" >/dev/null 2>&1; rc=$?
        if [ "$2" = bad ] && [ $rc -eq 0 ]; then echo "policy should REJECT $1 ($DESC_$1)"; FAILS=1; fi
        if [ "$2" = good ] && [ $rc -ne 0 ]; then echo "policy should ACCEPT $1 ($DESC_$1)"; FAILS=1; fi
      }
      # diffrun STUDENT_POLICY_FILES REF_POLICY [DATA_DIR] : compare accept/reject of every file in $T/c
      diffrun() {
        local sp="$1" rp="$2" dd="${3:-}" extra=""
        [ -n "$dd" ] && extra="--data $dd"
        opa check "$sp" >"$T/chk" 2>&1 || { echo "your policy does not compile:"; head -4 "$T/chk"; FAILS=1; return; }
        for f in "$T"/c/*.yaml; do
          conftest test --no-color -p "$rp" $extra "$f" >/dev/null 2>&1; r=$?
          conftest test --no-color -p "$sp" $extra "$f" >"$T/o" 2>&1; s=$?
          [ "$r" -ne 0 ] && r=1; [ "$s" -ne 0 ] && s=1
          if [ "$r" -ne "$s" ]; then
            [ "$r" = 1 ] && echo "policy should REJECT $(basename "$f") ($(sed -n 1p "$T/d_$(basename "$f" .yaml)" 2>/dev/null))" || echo "policy should ACCEPT $(basename "$f") ($(sed -n 1p "$T/d_$(basename "$f" .yaml)" 2>/dev/null))"
            FAILS=1
          fi
        done
      }
      cat > "$T/ref.rego" <<'REF'
      package main
      import rego.v1

      pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
      pod_spec := input.spec if input.kind == "Pod"

      containers contains c if some c in pod_spec.containers
      containers contains c if some c in pod_spec.initContainers

      allowed(image) if startswith(image, data.registries.allowed[_])

      deny contains msg if {
      	some c in containers
      	not allowed(c.image)
      	msg := sprintf("%s: image %q is not from an allowed registry", [input.metadata.name, c.image])
      }
      REF
      echo '{"registries": {"allowed": ["registry.example.test/"]}}' > "$T/dA/r.json"
      echo '{"registries": {"allowed": ["ghcr.io/acme/", "registry.example.test/"]}}' > "$T/dB/r.json"
      echo '{"registries": {"allowed": ["quay.io/team/"]}}' > "$T/dC/r.json"
      dep own registry.example.test/app:1; echo "image from the company registry" > "$T/d_own"
      dep ghcr ghcr.io/acme/app:1; echo "image from ghcr.io/acme" > "$T/d_ghcr"
      dep hub nginx:1.27; echo "a Docker Hub image" > "$T/d_hub"
      dep evil registry.example.test.evil.io/app:1; echo "a look-alike registry host" > "$T/d_evil"
      init initbad registry.example.test/app:1 ; sed -i 's|image: registry.example.test/app:1$|image: docker.io/library/busybox:1|;' "$T/c/initbad.yaml"; echo "an initContainer from another registry" > "$T/d_initbad"
      pod podown registry.example.test/p:1
      out=$(for d in dA dB dC; do diffrun "$P" "$T/ref.rego" "$T/$d"; done | sort -u)
      [ -z "$out" ] || { echo "$out"; exit 1; }
    hint_context: |
      Hint 1: `conftest test -p policy/registries.rego --data data manifests/*.yaml`. The JSON file's content appears under `data`, so `{"registries": {"allowed": [...]}}` is `data.registries.allowed`.
      Hint 2: `startswith(image, prefix)` compares text. Iterate the list with `data.registries.allowed[_]`, or write a helper rule `allowed(image) if startswith(image, data.registries.allowed[_])`.
      Hint 3: Deny when `not allowed(c.image)`. Keep the trailing `/` in the data so `registry.example.test/` does not match `registry.example.test.evil.io/`.
    explanation_context: |
      Separating policy (the rule) from data (the lists it uses) lets security change the allowed registries without touching the logic, and lets the same policy serve many teams with different data. This is how real admission policies work: the rule says "images must come from an approved registry" and the approved list is configuration. Matching on a prefix that ends with `/` avoids the classic mistake of matching `registry.example.test` against a host that merely starts with the same letters.
    solution_script: |
      cat > /home/labuser/work/day-89/policy/registries.rego <<'EOT'
      package main
      import rego.v1

      pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
      pod_spec := input.spec if input.kind == "Pod"

      containers contains c if some c in pod_spec.containers
      containers contains c if some c in pod_spec.initContainers

      allowed(image) if startswith(image, data.registries.allowed[_])

      deny contains msg if {
      	some c in containers
      	not allowed(c.image)
      	msg := sprintf("%s: image %q is not from an allowed registry", [input.metadata.name, c.image])
      }
      EOT
---

A checklist in a wiki is advice. A policy that runs on every pull request is a control. **Policy as code** writes the rules in a language a machine can evaluate, keeps them in git and tests them like software. Open Policy Agent (OPA) and its language Rego are the common choice, and `conftest` applies Rego policies to configuration files (Kubernetes YAML, Terraform, Dockerfiles).

## How Rego reads

A Rego file is a package of rules. Rules are true when all their conditions hold, and conftest looks for rules named `deny` (and `warn`) in package `main`: every message in `deny` is a failure. The input is the parsed document, available as `input`.

```rego
package main
import rego.v1

deny contains msg if {
	input.kind == "Deployment"
	input.spec.replicas < 2
	msg := sprintf("%s: use at least 2 replicas", [input.metadata.name])
}
```

```bash
conftest test -p policy manifests/*.yaml
```

A condition that refers to something undefined (a missing field) makes the whole rule false rather than raising an error, so `not c.resources.limits.cpu` is true when the field is absent.

[[lab-task:1]]

## Testing policies

`opa test` runs every rule whose name starts with `test_`. A test replaces `input` with `with input as {...}`. Write at least one allowed and one denied case per rule, plus the awkward shapes: several containers, init containers, a different `kind`.

```rego
test_replicas_one_is_denied if {
	count(deny) > 0 with input as {"kind": "Deployment", "metadata": {"name": "x"}, "spec": {"replicas": 1}}
}
```

[[lab-task:2]]

## Policy plus data

Rules should not contain lists that change. Put them in data files and read them as `data.<path>`. conftest loads data with `--data DIR`, and OPA bundles do the same in production. The same policy then works for every environment, and changing an allow-list is a one-line data change with its own review.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d89-q1", "type": "mcq",
    "prompt": "A Rego rule refers to input.spec.template.spec.containers, but the document is a bare Pod. What happens?",
    "options": [
      {"id": "a", "text": "The path is undefined, so the rule is not true and the Pod is not checked at all; you need a rule for the Pod shape too"},
      {"id": "b", "text": "conftest raises an error and stops"},
      {"id": "c", "text": "The Pod is rejected automatically"},
      {"id": "d", "text": "Rego converts the Pod into a Deployment"}
    ],
    "correct": "a",
    "explanation": "Undefined makes a rule silently false. That is why policy tests must include every document shape you intend to cover." },
  { "id": "d89-q2", "type": "mcq",
    "prompt": "Why run the same policy both in CI and as an admission controller in the cluster?",
    "options": [
      {"id": "a", "text": "CI gives fast feedback to the author, and admission enforces the rule for everything that reaches the cluster, including changes that skipped CI"},
      {"id": "b", "text": "They are required to be different languages"},
      {"id": "c", "text": "Admission controllers cannot read YAML"},
      {"id": "d", "text": "CI is slower than the cluster"}
    ],
    "correct": "a",
    "explanation": "Shift-left checks help people; admission control is the guarantee. Using one policy source for both avoids drift between them." }
] }
```
