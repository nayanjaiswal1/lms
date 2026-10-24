---
kind: lesson
id_key: 100-days/day-90/lesson
course: 100-days-of-devops
section: day-90-pod-security
section_title: "Day 90: Pod security"
section_position: 107
title: "Day 90: Harden a Deployment, enforce Pod Security Admission and isolate with NetworkPolicy"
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
    D=/home/labuser/work/day-90
    mkdir -p "$D/.orig" "$D/k8s"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/k8s/deployment.yaml" <<'EOT'
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: api
      namespace: payments
    spec:
      replicas: 2
      selector:
        matchLabels: {app: api}
      template:
        metadata:
          labels: {app: api}
        spec:
          hostNetwork: true
          initContainers:
          - name: wait-db
            image: busybox:1.36
            command: ["sh", "-c", "until nc -z db 5432; do sleep 1; done"]
            securityContext:
              privileged: true
          containers:
          - name: api
            image: registry.example.test/pay/api:2.3.1
            ports:
            - containerPort: 8080
              hostPort: 8080
            securityContext:
              privileged: true
              runAsUser: 0
              capabilities:
                add: ["SYS_ADMIN", "NET_ADMIN"]
            volumeMounts:
            - name: docker-sock
              mountPath: /var/run/docker.sock
          volumes:
          - name: docker-sock
            hostPath:
              path: /var/run/docker.sock
    EOT
      cp "$D/k8s/deployment.yaml" "$D/.orig/deployment.yaml"
      cat > "$D/README.txt" <<'EOT'
    Day 90: Pod security, graded without a cluster. The manifests live in k8s/.
    Validate the schema offline with:
      kubeconform -strict -kubernetes-version 1.31.0 \
        -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' k8s/*.yaml
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: harden-deployment
    title: Make the Deployment meet the restricted standard
    points: 35
    is_stateful: true
    description: |
      `/home/labuser/work/day-90/k8s/deployment.yaml` is a payment API that runs with far too many privileges. Edit it so that every container, including the init container, meets the Kubernetes **restricted** Pod Security Standard:

      - not privileged, `allowPrivilegeEscalation: false`
      - `runAsNonRoot: true` and not user 0
      - `seccompProfile` of type `RuntimeDefault`
      - drop `ALL` capabilities (adding back only `NET_BIND_SERVICE` is allowed)
      - `readOnlyRootFilesystem: true`
      - no `hostNetwork`, `hostPID`, `hostIPC`, `hostPath` volumes or `hostPort`

      Keep the name, namespace, replicas, selector, images, container port and init container. The app writes temporary files to `/tmp`, so mount an `emptyDir` volume there. There is no cluster in this lab: the check validates the schema with kubeconform and evaluates a policy that encodes the standard.
    verification_script: |
      D=/home/labuser/work/day-90
      F="$D/k8s/deployment.yaml"
      [ -s "$F" ] || { echo "k8s/deployment.yaml not found"; exit 1; }
      kc() { kubeconform -strict -kubernetes-version 1.31.0 -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' -summary "$@"; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; mkdir "$T/p"
      kc "$F" >"$T/kc" 2>&1 || { echo "the manifest is not valid Kubernetes:"; head -4 "$T/kc"; exit 1; }
      python3 - "$F" "$D/.orig/deployment.yaml" <<'PY'
      import sys, yaml
      new = yaml.safe_load(open(sys.argv[1])); old = yaml.safe_load(open(sys.argv[2]))
      def get(d):
          s = d["spec"]["template"]["spec"]
          return d["metadata"]["name"], d["metadata"]["namespace"], d["spec"]["replicas"], d["spec"]["selector"], [(c["name"], c["image"], [p["containerPort"] for p in c.get("ports", [])]) for c in s["containers"]], [(c["name"], c["image"]) for c in s.get("initContainers", [])]
      try:
          if get(new) != get(old): print("keep the name, namespace, replicas, selector, images, ports and init container: only harden the security settings"); sys.exit(1)
          s = new["spec"]["template"]["spec"]
          mounts = [m for m in s["containers"][0].get("volumeMounts", []) if m.get("mountPath") == "/tmp"]
          vols = {v["name"]: v for v in s.get("volumes", [])}
          if not mounts or "emptyDir" not in vols.get(mounts[0]["name"], {}):
              print("the app writes to /tmp: with a read-only root filesystem it needs an emptyDir volume mounted at /tmp"); sys.exit(1)
      except (KeyError, TypeError, IndexError):
          print("the manifest lost required fields"); sys.exit(1)
      PY
      [ $? -eq 0 ] || exit 1
      cat > "$T/p/restricted.rego" <<'REGO'
      package main
      import rego.v1

      pod_spec := input.spec.template.spec if input.kind == "Deployment"
      pod_spec := input.spec if input.kind == "Pod"

      psc := object.get(pod_spec, "securityContext", {})

      all_containers contains c if some c in pod_spec.containers
      all_containers contains c if some c in object.get(pod_spec, "initContainers", [])

      csc(c) := object.get(c, "securityContext", {})
      eff(c, key, default) := object.get(csc(c), key, object.get(psc, key, default))
      seccomp(c) := t if {
      	t := object.get(object.get(csc(c), "seccompProfile", object.get(psc, "seccompProfile", {})), "type", "")
      }

      deny contains sprintf("%s: privileged container", [c.name]) if {
      	some c in all_containers
      	object.get(csc(c), "privileged", false) == true
      }
      deny contains sprintf("%s: allowPrivilegeEscalation must be false", [c.name]) if {
      	some c in all_containers
      	object.get(csc(c), "allowPrivilegeEscalation", true) != false
      }
      deny contains sprintf("%s: must run as non-root (runAsNonRoot: true)", [c.name]) if {
      	some c in all_containers
      	eff(c, "runAsNonRoot", false) != true
      }
      deny contains sprintf("%s: runs as user 0", [c.name]) if {
      	some c in all_containers
      	eff(c, "runAsUser", 1) == 0
      }
      deny contains sprintf("%s: seccompProfile must be RuntimeDefault or Localhost", [c.name]) if {
      	some c in all_containers
      	not seccomp(c) in {"RuntimeDefault", "Localhost"}
      }
      deny contains sprintf("%s: must drop ALL capabilities", [c.name]) if {
      	some c in all_containers
      	not "ALL" in object.get(object.get(csc(c), "capabilities", {}), "drop", [])
      }
      deny contains sprintf("%s: may only add NET_BIND_SERVICE", [c.name]) if {
      	some c in all_containers
      	some cap in object.get(object.get(csc(c), "capabilities", {}), "add", [])
      	cap != "NET_BIND_SERVICE"
      }
      deny contains sprintf("%s: readOnlyRootFilesystem must be true", [c.name]) if {
      	some c in all_containers
      	object.get(csc(c), "readOnlyRootFilesystem", false) != true
      }
      deny contains sprintf("host namespace %s is shared", [k]) if {
      	some k in ["hostNetwork", "hostPID", "hostIPC"]
      	object.get(pod_spec, k, false) == true
      }
      deny contains sprintf("volume %s is a hostPath", [v.name]) if {
      	some v in object.get(pod_spec, "volumes", [])
      	v.hostPath
      }
      deny contains sprintf("%s: hostPort is not allowed", [c.name]) if {
      	some c in all_containers
      	some p in object.get(c, "ports", [])
      	p.hostPort
      }
      REGO
      conftest test --no-color -p "$T/p" "$F" 2>&1 | grep '^FAIL' | sed 's/^FAIL - [^ ]* - main - //' > "$T/o"
      if [ -s "$T/o" ]; then echo "not compliant with the restricted Pod Security Standard:"; sed 's/^/  /' "$T/o"; exit 1; fi
    hint_context: |
      Hint 1: Pod-level settings go in `spec.template.spec.securityContext` (`runAsNonRoot`, `runAsUser`, `seccompProfile`). Settings such as `allowPrivilegeEscalation`, `capabilities` and `readOnlyRootFilesystem` exist only at container level, so repeat them for the init container too.
      Hint 2: Validate often: `kubeconform -strict -kubernetes-version 1.31.0 -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' k8s/deployment.yaml`.
      Hint 3: Remove `hostNetwork`, `hostPort`, the `hostPath` volume and its mount. Add `volumes: [{name: tmp, emptyDir: {}}]` and `volumeMounts: [{name: tmp, mountPath: /tmp}]` to the `api` container. Set `runAsUser: 10001` at pod level.
    explanation_context: |
      The Pod Security Standards define three profiles: privileged (no limits), baseline (blocks known escalations such as privileged containers and host namespaces) and restricted (current hardening practice: non-root, no escalation, dropped capabilities, seccomp). A container that is privileged, shares the host network or mounts the Docker socket can take over the node, so one application flaw becomes a cluster compromise. A read-only root filesystem stops an attacker writing tools into the container; the `emptyDir` gives the app a scratch space without opening the image layers.
    solution_script: |
      cat > /home/labuser/work/day-90/k8s/deployment.yaml <<'EOT'
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: api
        namespace: payments
      spec:
        replicas: 2
        selector:
          matchLabels: {app: api}
        template:
          metadata:
            labels: {app: api}
          spec:
            securityContext:
              runAsNonRoot: true
              runAsUser: 10001
              seccompProfile: {type: RuntimeDefault}
            initContainers:
            - name: wait-db
              image: busybox:1.36
              command: ["sh", "-c", "until nc -z db 5432; do sleep 1; done"]
              securityContext:
                allowPrivilegeEscalation: false
                readOnlyRootFilesystem: true
                capabilities: {drop: ["ALL"]}
            containers:
            - name: api
              image: registry.example.test/pay/api:2.3.1
              ports:
              - containerPort: 8080
              securityContext:
                allowPrivilegeEscalation: false
                readOnlyRootFilesystem: true
                capabilities: {drop: ["ALL"]}
              volumeMounts:
              - name: tmp
                mountPath: /tmp
            volumes:
            - name: tmp
              emptyDir: {}
      EOT
  - id_key: psa-namespace
    title: Enforce the standard with Pod Security Admission labels
    points: 30
    is_stateful: true
    description: |
      Pod Security Admission is built into Kubernetes and configured with namespace labels. Write `k8s/namespace.yaml` with a single Namespace `payments` that:

      - **enforces** the `restricted` level, pinned to version `v1.31`
      - **audits** and **warns** at the `restricted` level too
    verification_script: |
      D=/home/labuser/work/day-90
      F="$D/k8s/namespace.yaml"
      [ -s "$F" ] || { echo "k8s/namespace.yaml not found"; exit 1; }
      kc() { kubeconform -strict -kubernetes-version 1.31.0 -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' -summary "$@"; }
      kc "$F" >/tmp/kc.$$ 2>&1 || { echo "namespace.yaml is not valid Kubernetes:"; head -4 /tmp/kc.$$; rm -f /tmp/kc.$$; exit 1; }
      rm -f /tmp/kc.$$
      python3 - "$F" <<'PY'
      import sys, yaml
      docs = [d for d in yaml.safe_load_all(open(sys.argv[1])) if d]
      if len(docs) != 1 or docs[0].get("kind") != "Namespace" or docs[0]["metadata"].get("name") != "payments":
          print("namespace.yaml must hold exactly one Namespace named payments"); sys.exit(1)
      l = docs[0]["metadata"].get("labels") or {}
      P = "pod-security.kubernetes.io/"
      for mode in ("enforce", "audit", "warn"):
          if l.get(P + mode) != "restricted":
              print("label %s%s must be restricted (found %r)" % (P, mode, l.get(P + mode))); sys.exit(1)
      if l.get(P + "enforce-version") != "v1.31":
          print("pin the enforced version: %senforce-version: v1.31 (found %r)" % (P, l.get(P + "enforce-version"))); sys.exit(1)
      PY
    hint_context: |
      Hint 1: Labels have the form `pod-security.kubernetes.io/<mode>: <level>` with mode `enforce`, `audit` or `warn`, and the optional `<mode>-version`.
      Hint 2: A Namespace is `apiVersion: v1`, `kind: Namespace`, with `metadata.name` and `metadata.labels`.
      Hint 3: Labels: `pod-security.kubernetes.io/enforce: restricted`, `pod-security.kubernetes.io/enforce-version: v1.31`, `pod-security.kubernetes.io/audit: restricted`, `pod-security.kubernetes.io/warn: restricted`.
    explanation_context: |
      `enforce` rejects pods that violate the level, `audit` records violations in the audit log and `warn` prints a warning to the user who applied the manifest. Rolling a stricter level out normally starts with `warn` and `audit` to see what would break, then turns on `enforce`. Pinning `enforce-version` keeps the rules stable when Kubernetes is upgraded and the definition of the level changes; `latest` follows the cluster. The labels live on the namespace, so who may change namespace labels is itself a security decision.
    solution_script: |
      cat > /home/labuser/work/day-90/k8s/namespace.yaml <<'EOT'
      apiVersion: v1
      kind: Namespace
      metadata:
        name: payments
        labels:
          pod-security.kubernetes.io/enforce: restricted
          pod-security.kubernetes.io/enforce-version: v1.31
          pod-security.kubernetes.io/audit: restricted
          pod-security.kubernetes.io/warn: restricted
      EOT
  - id_key: netpol
    title: Isolate the API with NetworkPolicies
    points: 35
    is_stateful: true
    description: |
      By default every pod can talk to every other pod. Write `k8s/netpol.yaml` (namespace `payments`, one or more NetworkPolicy documents) so that:

      - everything in the namespace is denied by default, ingress and egress
      - pods labelled `app: api` accept TCP 8080 only from pods in namespaces labelled `team: frontend`
      - pods labelled `app: api` may send DNS queries (UDP and TCP 53) to the `kube-system` namespace, and nothing else

      The check evaluates your policies against a set of connections with the NetworkPolicy rules.
    verification_script: |
      D=/home/labuser/work/day-90
      F="$D/k8s/netpol.yaml"
      [ -s "$F" ] || { echo "k8s/netpol.yaml not found"; exit 1; }
      kc() { kubeconform -strict -kubernetes-version 1.31.0 -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' -summary "$@"; }
      kc "$F" >/tmp/kc.$$ 2>&1 || { echo "netpol.yaml is not valid Kubernetes:"; head -4 /tmp/kc.$$; rm -f /tmp/kc.$$; exit 1; }
      rm -f /tmp/kc.$$
      python3 - "$F" <<'PY'
      import sys, yaml, ipaddress
      pols = [d for d in yaml.safe_load_all(open(sys.argv[1])) if d]
      for p in pols:
          if p.get("kind") != "NetworkPolicy" or p["metadata"].get("namespace") != "payments":
              print("every document must be a NetworkPolicy in namespace payments"); sys.exit(1)
      NS = {"payments": {"kubernetes.io/metadata.name": "payments"},
            "frontend": {"kubernetes.io/metadata.name": "frontend", "team": "frontend"},
            "backend": {"kubernetes.io/metadata.name": "backend", "team": "backend"},
            "kube-system": {"kubernetes.io/metadata.name": "kube-system"}}
      def sel(s, labels):
          if s is None: return False
          for k, v in (s.get("matchLabels") or {}).items():
              if labels.get(k) != v: return False
          for e in s.get("matchExpressions") or []:
              k, op, vals = e["key"], e["operator"], e.get("values") or []
              if op == "In" and labels.get(k) not in vals: return False
              if op == "NotIn" and labels.get(k) in vals: return False
              if op == "Exists" and k not in labels: return False
              if op == "DoesNotExist" and k in labels: return False
          return True
      def port_ok(ports, proto, port):
          if not ports: return True
          for p in ports:
              if (p.get("protocol") or "TCP") != proto: continue
              pp = p.get("port")
              if pp is None: return True
              end = p.get("endPort", pp)
              if isinstance(pp, int) and pp <= port <= end: return True
          return False
      def peer_ok(peers, peer):
          if not peers: return True
          for q in peers:
              if "ipBlock" in q:
                  if peer.get("ip") and ipaddress.ip_address(peer["ip"]) in ipaddress.ip_network(q["ipBlock"]["cidr"]) and not any(ipaddress.ip_address(peer["ip"]) in ipaddress.ip_network(x) for x in q["ipBlock"].get("except", [])): return True
                  continue
              if peer.get("ip"): continue
              ns, pl = peer["ns"], peer["labels"]
              if "namespaceSelector" in q and "podSelector" in q:
                  if sel(q["namespaceSelector"], NS[ns]) and sel(q["podSelector"], pl): return True
              elif "namespaceSelector" in q:
                  if sel(q["namespaceSelector"], NS[ns]): return True
              elif "podSelector" in q:
                  if ns == "payments" and sel(q["podSelector"], pl): return True
          return False
      def allowed(direction, pod, peer, proto, port):
          key = "ingress" if direction == "Ingress" else "egress"
          chosen = []
          for p in pols:
              s = p["spec"]; types = s.get("policyTypes") or (["Ingress"] + (["Egress"] if s.get("egress") else []))
              if direction in types and sel(s.get("podSelector"), pod): chosen.append(s)
          if not chosen: return True
          for s in chosen:
              for r in s.get(key) or []:
                  if peer_ok(r.get("from" if key == "ingress" else "to"), peer) and port_ok(r.get("ports"), proto, port): return True
          return False
      api, other = {"app": "api"}, {"app": "other"}
      cases = [
       ("Ingress", api, {"ns": "frontend", "labels": {"app": "web"}}, "TCP", 8080, True, "pods in a namespace labelled team=frontend must reach api on TCP 8080"),
       ("Ingress", api, {"ns": "backend", "labels": {"app": "web"}}, "TCP", 8080, False, "other namespaces must not reach api"),
       ("Ingress", api, {"ns": "frontend", "labels": {"app": "web"}}, "TCP", 9090, False, "frontend may reach only port 8080"),
       ("Ingress", api, {"ns": "payments", "labels": {"app": "web"}}, "TCP", 8080, False, "pods in the same namespace must be denied unless allowed"),
       ("Ingress", other, {"ns": "frontend", "labels": {"app": "web"}}, "TCP", 8080, False, "other pods in payments must stay closed (default deny)"),
       ("Egress", api, {"ns": "kube-system", "labels": {"k8s-app": "kube-dns"}}, "UDP", 53, True, "api must resolve DNS (UDP 53 to kube-system)"),
       ("Egress", api, {"ns": "kube-system", "labels": {"k8s-app": "kube-dns"}}, "TCP", 53, True, "api must resolve DNS (TCP 53 to kube-system)"),
       ("Egress", api, {"ns": "backend", "labels": {"app": "db"}}, "TCP", 5432, False, "egress to other namespaces must be denied"),
       ("Egress", api, {"ip": "93.184.216.34"}, "TCP", 443, False, "egress to the internet must be denied"),
       ("Egress", other, {"ns": "kube-system", "labels": {"k8s-app": "kube-dns"}}, "UDP", 53, False, "other pods get no egress at all"),
      ]
      bad = 0
      for d, pod, peer, proto, port, want, why in cases:
          if allowed(d, pod, peer, proto, port) != want:
              print(("blocked but required: " if want else "allowed but must be denied: ") + why); bad = 1
      sys.exit(bad)
      PY
    hint_context: |
      Hint 1: A policy with `podSelector: {}` and `policyTypes: [Ingress, Egress]` and no rules denies everything for all pods in its namespace. Other policies then add allowances: the allowed traffic is the union of all the rules.
      Hint 2: `ingress[].from[].namespaceSelector.matchLabels` selects source namespaces by label, `ports` limits the port. For `kube-system`, use the label `kubernetes.io/metadata.name: kube-system`, which every namespace carries.
      Hint 3: Three documents separated by `---`: default-deny-all; allow-frontend-to-api (podSelector `app: api`, policyTypes `[Ingress]`); allow-api-dns (podSelector `app: api`, policyTypes `[Egress]`, ports 53 on UDP and TCP).
    explanation_context: |
      NetworkPolicies are additive allow-lists. Once any policy selects a pod for a direction, only traffic matched by some rule is allowed in that direction, so the pattern is one default-deny policy plus small policies that open exactly what is needed. They need a CNI plugin that enforces them (Calico, Cilium); without one the objects are accepted and do nothing. Remember DNS when you deny egress, or the app can no longer resolve names. Network isolation limits how far an attacker can move once a pod is compromised, which is why it sits next to a hardened securityContext.
    solution_script: |
      cat > /home/labuser/work/day-90/k8s/netpol.yaml <<'EOT'
      apiVersion: networking.k8s.io/v1
      kind: NetworkPolicy
      metadata:
        name: default-deny-all
        namespace: payments
      spec:
        podSelector: {}
        policyTypes: [Ingress, Egress]
      ---
      apiVersion: networking.k8s.io/v1
      kind: NetworkPolicy
      metadata:
        name: allow-frontend-to-api
        namespace: payments
      spec:
        podSelector:
          matchLabels: {app: api}
        policyTypes: [Ingress]
        ingress:
        - from:
          - namespaceSelector:
              matchLabels: {team: frontend}
          ports:
          - protocol: TCP
            port: 8080
      ---
      apiVersion: networking.k8s.io/v1
      kind: NetworkPolicy
      metadata:
        name: allow-api-dns
        namespace: payments
      spec:
        podSelector:
          matchLabels: {app: api}
        policyTypes: [Egress]
        egress:
        - to:
          - namespaceSelector:
              matchLabels:
                kubernetes.io/metadata.name: kube-system
          ports:
          - {protocol: UDP, port: 53}
          - {protocol: TCP, port: 53}
      EOT
---

A container is a process with a thin wall around it. Whether the wall holds depends on the settings you give the pod: which user it runs as, which Linux capabilities it keeps, whether it may share the host network, which network peers it can reach. Today you harden a Deployment, make the cluster refuse insecure ones, and isolate the pods on the network. There is no cluster in this lab; manifests are checked statically with kubeconform (schema) and policies (rules), the same checks you would run in CI before a real apply.

## The securityContext

`securityContext` exists on the pod (settings shared by all containers) and on each container (which override the pod's). The Kubernetes **Pod Security Standards** give names to sets of settings: *privileged*, *baseline* and *restricted*. For almost every application, restricted is achievable.

```yaml
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 10001
    seccompProfile: {type: RuntimeDefault}
  containers:
  - name: api
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities: {drop: ["ALL"]}
```

Init containers count too: they are often forgotten and are a classic place for a privileged shortcut.

[[lab-task:1]]

## Making the cluster say no

You can ask people to write secure manifests, or you can have the API server reject the others. **Pod Security Admission** is a built-in admission controller driven by namespace labels. Mode `enforce` blocks, `audit` logs, `warn` prints a message to the person running `kubectl apply`. Start strict for new namespaces and use `warn` first when tightening an existing one.

```yaml
metadata:
  name: payments
  labels:
    pod-security.kubernetes.io/enforce: restricted
    pod-security.kubernetes.io/enforce-version: v1.31
```

[[lab-task:2]]

## Network isolation

NetworkPolicy objects select pods by label and describe which traffic is allowed to or from them. If no policy selects a pod, everything is allowed; once one does, only the listed traffic is. The reliable pattern: a default-deny policy for the namespace, then small allow policies per flow.

```yaml
spec:
  podSelector: {}
  policyTypes: [Ingress, Egress]      # no rules: deny all
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d90-q1", "type": "mcq",
    "prompt": "A pod runs as root inside its container but with allowPrivilegeEscalation: false and all capabilities dropped. Why is that still worse than running as a non-root user?",
    "options": [
      {"id": "a", "text": "Root can write anywhere the filesystem permits and owns more files, and a kernel or runtime bug escapes with more power; non-root removes that whole class"},
      {"id": "b", "text": "Root containers cannot start"},
      {"id": "c", "text": "Dropping capabilities has no effect"},
      {"id": "d", "text": "There is no difference"}
    ],
    "correct": "a",
    "explanation": "Defence in depth: each setting removes a way to escalate. User id 0 inside the container is still uid 0 to the kernel unless a user namespace maps it." },
  { "id": "d90-q2", "type": "mcq",
    "prompt": "You apply a NetworkPolicy to a cluster whose network plugin does not support policies. What happens?",
    "options": [
      {"id": "a", "text": "The object is stored but nothing is enforced, so traffic stays open"},
      {"id": "b", "text": "All traffic is blocked"},
      {"id": "c", "text": "The apply fails with an error"},
      {"id": "d", "text": "Only egress is enforced"}
    ],
    "correct": "a",
    "explanation": "Enforcement is done by the CNI plugin. Without one, policies are inert, which is why you test that isolation actually works." }
] }
```
