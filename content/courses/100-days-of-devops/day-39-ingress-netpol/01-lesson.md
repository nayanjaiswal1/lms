---
kind: lesson
id_key: 100-days/day-39/lesson
course: 100-days-of-devops
section: day-39-ingress-netpol
section_title: "Day 39: Ingress and NetworkPolicy"
section_position: 46
title: "Day 39: Routing traffic in with Ingress and locking it down with NetworkPolicy"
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
    D=/home/labuser/work/day-39
    for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    mkdir -p "$D"
    for ns in shop prod; do kubectl create namespace $ns --dry-run=client -o yaml | kubectl apply -f - >/dev/null; done
    # Three services in the shop namespace. Note that their service ports differ.
    for spec in web:80 api:8080 admin:9000; do
      n=${spec%%:*}; p=${spec##*:}
      kubectl apply -n shop -f - >/dev/null <<EOF
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: $n}
    spec:
      replicas: 1
      selector: {matchLabels: {app: $n}}
      template:
        metadata: {labels: {app: $n}}
        spec:
          containers: [{name: $n, image: "nginx:1.27", ports: [{containerPort: $p}]}]
    ---
    apiVersion: v1
    kind: Service
    metadata: {name: $n-svc}
    spec:
      selector: {app: $n}
      ports: [{port: $p, targetPort: $p}]
    EOF
    done
    # A TLS secret for the host the ingress will serve.
    if ! kubectl -n shop get secret shop-tls >/dev/null 2>&1; then
      T=$(mktemp -d)
      openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj "/CN=shop.example.com" -keyout "$T/k" -out "$T/c" >/dev/null 2>&1
      kubectl -n shop create secret tls shop-tls --cert="$T/c" --key="$T/k" >/dev/null
      rm -rf "$T"
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF'
    Day 39. Namespace shop: services web-svc (80), api-svc (8080), admin-svc (9000) and the TLS secret shop-tls.
    Namespace prod: empty, for the network policies.
    This cluster stores Ingress and NetworkPolicy objects and validates them, but has no ingress controller and no network plugin: nothing is routed or blocked here.
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: ingress
    title: Publish the shop under one host with path routing and TLS
    points: 25
    is_stateful: true
    description: |
      In the namespace `shop`, create the Ingress `shop` for the class `nginx` that:

      - serves the host `shop.example.com`
      - sends the path `/api` (type `Prefix`) to the Service `api-svc` and the path `/` (type `Prefix`) to the Service `web-svc`
      - terminates TLS for `shop.example.com` with the secret `shop-tls`

      The Services already exist: look at their ports (`kubectl -n shop get svc`) and use the port each Service really exposes. The Service `admin-svc` must not be reachable from outside.
    verification_script: |
      i() { kubectl -n shop get ingress shop -o jsonpath="$1" 2>/dev/null; }
      [ "$(i '{.spec.ingressClassName}/{.spec.rules[0].host}')" = "nginx/shop.example.com" ] || { echo "Ingress shop needs ingressClassName nginx and the host shop.example.com"; exit 1; }
      [ "$(i '{.spec.tls[0].hosts[0]}/{.spec.tls[0].secretName}')" = "shop.example.com/shop-tls" ] || { echo "TLS for shop.example.com must use the secret shop-tls"; exit 1; }
      paths=$(i '{range .spec.rules[0].http.paths[*]}{.path}|{.pathType}|{.backend.service.name}|{.backend.service.port.number}{"\n"}{end}')
      sp() { kubectl -n shop get svc "$1" -o jsonpath='{.spec.ports[0].port}'; }
      echo "$paths" | grep -qx "/api|Prefix|api-svc|$(sp api-svc)" || { echo "path /api (Prefix) must go to api-svc on the port the Service exposes ($(sp api-svc))"; exit 1; }
      echo "$paths" | grep -qx "/|Prefix|web-svc|$(sp web-svc)" || { echo "path / (Prefix) must go to web-svc on the port the Service exposes ($(sp web-svc))"; exit 1; }
      [ "$(echo "$paths" | grep -c .)" = 2 ] || { echo "the Ingress must have exactly the two paths /api and /"; exit 1; }
      ! kubectl -n shop get ingress -o yaml | grep -q admin-svc || { echo "admin-svc must not be exposed by any Ingress"; exit 1; }
    hint_context: |
      Hint 1: `kubectl -n shop get svc` lists the ports. A backend is `service: {name: ..., port: {number: ...}}` and the number is the Service port, not the container port.
      Hint 2: Under `rules[].http.paths[]` every entry needs `path`, `pathType` (`Prefix`, `Exact` or `ImplementationSpecific`) and `backend`. TLS is a separate list: `tls: [{hosts: [shop.example.com], secretName: shop-tls}]`.
      Hint 3: `kubectl create ingress shop --class=nginx --rule='shop.example.com/api*=api-svc:8080,tls=shop-tls' --rule='shop.example.com/*=web-svc:80,tls=shop-tls' --dry-run=client -o yaml` generates a manifest to check against.
    explanation_context: |
      A Service exposes pods inside the cluster; an Ingress describes how HTTP(S) traffic from outside is routed to Services, by host and path, and where TLS ends. The Ingress object is only a description: an **ingress controller** (nginx, Traefik, a cloud load balancer) watches it and does the work, and `ingressClassName` says which controller owns the object. The longest matching path wins, so `/api` is chosen over `/` for `/api/orders`. The backend port must be the port of the Service, a frequent mistake when the container listens on another number. A service that is not named by any Ingress is not published, which is how `admin-svc` stays internal.
    solution_script: |
      kubectl apply -n shop -f - <<'EOF'
      apiVersion: networking.k8s.io/v1
      kind: Ingress
      metadata: {name: shop}
      spec:
        ingressClassName: nginx
        tls:
        - hosts: [shop.example.com]
          secretName: shop-tls
        rules:
        - host: shop.example.com
          http:
            paths:
            - path: /api
              pathType: Prefix
              backend: {service: {name: api-svc, port: {number: 8080}}}
            - path: /
              pathType: Prefix
              backend: {service: {name: web-svc, port: {number: 80}}}
      EOF
  - id_key: default-deny
    title: Deny all incoming traffic, then allow only the frontend to the database
    points: 25
    is_stateful: true
    description: |
      In the namespace `prod`, create two NetworkPolicies:

      1. `default-deny`: selects **every** pod of the namespace and denies all ingress (policy type `Ingress` only, no rules)
      2. `allow-frontend-to-db`: selects the pods with the label `app=db` and allows ingress **only** from pods with the label `role=frontend` (from the same namespace) to TCP port `5432`. Policy type `Ingress` only

      Nothing here is enforced (no network plugin), so the check reads your policies.
    verification_script: |
      p() { kubectl -n prod get networkpolicy "$1" -o jsonpath="$2" 2>/dev/null; }
      [ "$(p default-deny '{.spec.podSelector}|{.spec.policyTypes}|{.spec.ingress}|{.spec.egress}')" = '{}|["Ingress"]||' ] || { echo "default-deny must select all pods (podSelector: {}), have policyTypes [Ingress] and no ingress or egress rules"; exit 1; }
      a=allow-frontend-to-db
      [ "$(p $a '{.spec.podSelector.matchLabels}|{.spec.policyTypes}')" = '{"app":"db"}|["Ingress"]' ] || { echo "$a must select app=db and have policyTypes [Ingress]"; exit 1; }
      [ "$(p $a '{.spec.ingress}')" = '[{"from":[{"podSelector":{"matchLabels":{"role":"frontend"}}}],"ports":[{"port":5432,"protocol":"TCP"}]}]' ] || { echo "$a must allow only pods with role=frontend (no namespaceSelector, no ipBlock) to TCP 5432. Found: $(p $a '{.spec.ingress}')"; exit 1; }
    hint_context: |
      Hint 1: `podSelector: {}` selects all pods in the namespace. A policy that lists `policyTypes: [Ingress]` and has no `ingress` rules allows nothing in.
      Hint 2: A rule is `ingress: [{from: [{podSelector: {matchLabels: {role: frontend}}}], ports: [{protocol: TCP, port: 5432}]}]`. Policies are additive: the allow adds to the deny.
      Hint 3: Put both objects in one file with `---` between them, apply with `kubectl -n prod apply -f`, and read them back with `kubectl -n prod get netpol -o yaml`.
    explanation_context: |
      By default every pod can talk to every other pod. A NetworkPolicy changes that for the pods it selects, and once any policy selects a pod for ingress, only traffic that some policy allows reaches it. That is why the usual pattern is a default-deny per namespace followed by narrow allow policies: the allow rules are added together (a union), there is no "deny" rule. The `from` list has three kinds of peers: `podSelector` (pods in the same namespace), `namespaceSelector` (whole namespaces) and `ipBlock` (CIDR ranges). Listing a `podSelector` and a `namespaceSelector` in the same item means "and", in separate items means "or", a distinction that has opened many accidental holes. Policies only take effect with a network plugin that implements them.
    solution_script: |
      kubectl apply -n prod -f - <<'EOF'
      apiVersion: networking.k8s.io/v1
      kind: NetworkPolicy
      metadata: {name: default-deny}
      spec:
        podSelector: {}
        policyTypes: [Ingress]
      ---
      apiVersion: networking.k8s.io/v1
      kind: NetworkPolicy
      metadata: {name: allow-frontend-to-db}
      spec:
        podSelector: {matchLabels: {app: db}}
        policyTypes: [Ingress]
        ingress:
        - from:
          - podSelector: {matchLabels: {role: frontend}}
          ports:
          - {protocol: TCP, port: 5432}
      EOF
  - id_key: egress-dns
    title: Restrict what the web tier may call, without breaking DNS
    points: 25
    is_stateful: true
    description: |
      The web pods (`app=web`) in `prod` may only call two things. Create the NetworkPolicy `web-egress` in `prod` with policy type `Egress` only, selecting `app=web`, that allows:

      - pods with the label `app=api` in the same namespace, on TCP port `8080`
      - DNS: both UDP and TCP port `53` to the pods of the namespace `kube-system` (select the namespace by its automatic label `kubernetes.io/metadata.name=kube-system`)

      Anything else must stay blocked: no `ipBlock`, no namespace selector that matches every namespace.
    verification_script: |
      p() { kubectl -n prod get networkpolicy web-egress -o jsonpath="$1" 2>/dev/null; }
      [ "$(p '{.spec.podSelector.matchLabels}|{.spec.policyTypes}')" = '{"app":"web"}|["Egress"]' ] || { echo "web-egress must select app=web and have policyTypes [Egress]"; exit 1; }
      e=$(p '{.spec.egress}')
      [ -n "$e" ] || { echo "web-egress has no egress rules"; exit 1; }
      has() { printf '%s' "$e" | grep -qF -- "$1"; }
      has '{"ports":[{"port":8080,"protocol":"TCP"}],"to":[{"podSelector":{"matchLabels":{"app":"api"}}}]}' || { echo "allow app=api on TCP 8080 in one rule"; exit 1; }
      has '"to":[{"namespaceSelector":{"matchLabels":{"kubernetes.io/metadata.name":"kube-system"}}}]}' || { echo "select kube-system by the label kubernetes.io/metadata.name for DNS"; exit 1; }
      has '"port":53,"protocol":"UDP"' && has '"port":53,"protocol":"TCP"' || { echo "DNS needs UDP and TCP port 53"; exit 1; }
      ! has ipBlock || { echo "ipBlock would open egress to address ranges: remove it"; exit 1; }
      ! has '"namespaceSelector":{}' || { echo "an empty namespaceSelector matches every namespace"; exit 1; }
      [ "$(printf '%s' "$e" | grep -o '"to":' | wc -l)" = 2 ] || { echo "expected exactly two egress rules (api and DNS), each with a 'to' list"; exit 1; }
    hint_context: |
      Hint 1: Egress rules look like ingress rules but use `to:` instead of `from:`. Once a pod is selected for egress, everything not allowed is blocked, including DNS lookups, which is why the DNS rule is needed.
      Hint 2: Two items in the `egress` list: `{to: [{podSelector: {matchLabels: {app: api}}}], ports: [{protocol: TCP, port: 8080}]}` and `{to: [{namespaceSelector: {matchLabels: {kubernetes.io/metadata.name: kube-system}}}], ports: [{protocol: UDP, port: 53}, {protocol: TCP, port: 53}]}`.
      Hint 3: `kubectl get ns kube-system --show-labels` shows the label every namespace gets automatically, so you can select a namespace by name.
    explanation_context: |
      Restricting egress is the stricter half of NetworkPolicy, and the usual first surprise is that name resolution stops working: DNS is a request to the cluster DNS pods in `kube-system`, over UDP (and TCP for large answers) on port 53, and a policy that does not allow it breaks every call that uses a Service name. Selecting a namespace needs a label, and since Kubernetes 1.21 every namespace carries `kubernetes.io/metadata.name`, so no manual labelling is required. Keep rules narrow: an `ipBlock` of `0.0.0.0/0` or an empty `namespaceSelector` turns the policy into "allow everything" for that part.
    solution_script: |
      kubectl apply -n prod -f - <<'EOF'
      apiVersion: networking.k8s.io/v1
      kind: NetworkPolicy
      metadata: {name: web-egress}
      spec:
        podSelector: {matchLabels: {app: web}}
        policyTypes: [Egress]
        egress:
        - to:
          - podSelector: {matchLabels: {app: api}}
          ports:
          - {protocol: TCP, port: 8080}
        - to:
          - namespaceSelector: {matchLabels: {kubernetes.io/metadata.name: kube-system}}
          ports:
          - {protocol: UDP, port: 53}
          - {protocol: TCP, port: 53}
      EOF
---

Getting traffic into a cluster, and controlling traffic inside it, are two separate problems with two objects. An **Ingress** routes external HTTP(S) requests to Services by host and path. A **NetworkPolicy** decides which pods may talk to which. This lab stores and validates both, but it has no ingress controller and no network plugin, so nothing is routed or blocked: you practise writing the objects correctly, and the check reads them back.

## Ingress: host, path and TLS

An Ingress lists rules. Each rule has a `host` and a list of `paths`, and each path has a `path`, a `pathType` and a `backend` Service with a port **number** (the Service's port). `Prefix` matches `/api` and everything below it, `Exact` only that path. When several paths match, the longest wins. A `tls` section names the hosts and the Secret that holds the certificate and key. `ingressClassName` selects the controller that implements the object; without a controller the Ingress does nothing.

```bash
kubectl -n shop get svc
kubectl create ingress shop --class=nginx \
  --rule='shop.example.com/api*=api-svc:8080,tls=shop-tls' --dry-run=client -o yaml
```

Services not named in any Ingress stay internal. Exposing only what is listed is the point of the object.

[[lab-task:1]]

## NetworkPolicy: default deny, then allow

Without policies, any pod can reach any pod, in any namespace. A NetworkPolicy selects pods (`podSelector`) and lists allowed traffic. Once a pod is selected by a policy of type `Ingress`, only the ingress traffic that some policy allows reaches it, and the same holds for `Egress`. Policies are additive and there are no deny rules, so the safe design is one **default-deny** policy per namespace (`podSelector: {}`, no rules) and then narrow allow policies for each flow.

```yaml
ingress:
- from:
  - podSelector: {matchLabels: {role: frontend}}
  ports:
  - {protocol: TCP, port: 5432}
```

Peers are `podSelector`, `namespaceSelector` and `ipBlock`. Two selectors in **one** list item are combined with AND; in separate items they are OR. The difference between the two spellings is a classic source of rules that are much wider than intended.

[[lab-task:2]]

## Egress, and the DNS trap

Egress policies limit what pods may call. As soon as a pod is selected for egress, everything not allowed is blocked, and that includes DNS: the lookup goes to the cluster DNS pods in `kube-system` on port 53 (UDP, and TCP for large answers). A policy that forgets it breaks every call by service name while calls by IP still work, which makes the fault hard to spot. Select the namespace with the label `kubernetes.io/metadata.name`, which every namespace has.

```bash
kubectl get ns kube-system --show-labels
kubectl -n prod get netpol -o yaml
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d39-q1", "type": "mcq",
    "prompt": "A namespace has one NetworkPolicy that selects all pods and lists policyTypes [Ingress] with no rules. A second policy allows port 5432 on the database pods from pods labelled role=frontend. What can reach the database?",
    "options": [
      {"id": "a", "text": "Only frontend pods on port 5432; the policies are added together and everything else is denied"},
      {"id": "b", "text": "Nothing, because the deny policy wins over the allow"},
      {"id": "c", "text": "Every pod, because the second policy replaces the first"},
      {"id": "d", "text": "Only pods in other namespaces"}
    ],
    "correct": "a",
    "explanation": "There are no deny rules: allowed traffic is the union of what all selecting policies allow, and what no policy allows is dropped." },
  { "id": "d39-q2", "type": "mcq",
    "prompt": "After an egress policy is applied to the web pods, calls to http://api:8080 fail with a name resolution error, but calls to the API's IP address work. What is missing?",
    "options": [
      {"id": "a", "text": "An egress rule allowing DNS (UDP and TCP port 53) to the cluster DNS pods"},
      {"id": "b", "text": "An Ingress for the api Service"},
      {"id": "c", "text": "A larger pod memory limit"},
      {"id": "d", "text": "The policy type Ingress"}
    ],
    "correct": "a",
    "explanation": "Name lookups are traffic to the DNS pods too. Once egress is restricted they need their own explicit allow rule." }
] }
```
