---
kind: lesson
id_key: 100-days/day-33/lesson
course: 100-days-of-devops
section: day-33-services-endpoints
section_title: "Day 33: Services and endpoints"
section_position: 39
title: "Day 33: Services, selectors and endpoints"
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
    mkdir -p /home/labuser/work/day-33
    # Two running workloads, and one service somebody mistyped. Seeded once so a re-run keeps the student's fix.
    kubectl get deployment backend >/dev/null 2>&1 || kubectl create deployment backend --image=nginx:1.27 --replicas=2 --port=8080
    kubectl get deployment frontend >/dev/null 2>&1 || kubectl create deployment frontend --image=nginx:1.27 --replicas=2 --port=80
    kubectl rollout status deployment/backend --timeout=90s
    kubectl rollout status deployment/frontend --timeout=90s
    if ! kubectl get service broken-svc >/dev/null 2>&1; then
      kubectl create service clusterip broken-svc --tcp=80:8080
      kubectl set selector service broken-svc app=backnd
    fi
  tasks:
  - id_key: clusterip
    title: Expose the backend with a ClusterIP service
    points: 25
    is_stateful: true
    description: |
      The Deployment `backend` runs two pods labelled `app=backend`, listening on port `8080`. Create a service named `backend-svc` of type ClusterIP that listens on port `80` and forwards to port `8080` of those pods.

      Check that it found the pods: `kubectl get endpoints backend-svc` must list two addresses.
    verification_script: |
      #!/bin/bash
      s=$(kubectl get service backend-svc -o jsonpath='{.spec.type}|{.spec.ports[0].port}|{.spec.ports[0].targetPort}|{.spec.selector.app}' 2>/dev/null) || { echo "service backend-svc not found"; exit 1; }
      test "$s" = "ClusterIP|80|8080|backend" || { echo "backend-svc must be ClusterIP, port 80 to targetPort 8080, selecting app=backend (type|port|targetPort|selector = $s)"; exit 1; }
      e=$(kubectl get endpoints backend-svc -o jsonpath='{.subsets[*].addresses[*].ip}|{.subsets[0].ports[0].port}')
      n=$(echo "${e%%|*}" | wc -w)
      test "$n|${e##*|}" = "2|8080" || { echo "backend-svc must have 2 endpoints on port 8080 (found $n on port ${e##*|})"; exit 1; }
    hint_context: |
      Hint 1: `kubectl expose deployment backend --help` shows how to create a service for a Deployment.
      Hint 2: `--port` is the service port, `--target-port` the container port; the name is set with `--name`.
      Hint 3: `kubectl expose deployment backend --name=backend-svc --port=80 --target-port=8080`.
    explanation_context: |
      A pod's IP changes every time it is replaced, so clients never use it directly. A service gives a set of pods one stable virtual IP (and a DNS name, `backend-svc.default.svc.cluster.local` in a real cluster). `port` is what clients connect to, `targetPort` is where the container listens, and the `selector` decides which pods are behind it. The endpoints object lists the ready pod addresses that currently match: two pods behind the selector means two endpoints, which is the quickest way to see that a service works.
    solution_script: |
      kubectl delete service backend-svc --ignore-not-found >/dev/null
      kubectl expose deployment backend --name=backend-svc --port=80 --target-port=8080
      for i in $(seq 1 20); do [ -n "$(kubectl get endpoints backend-svc -o jsonpath='{.subsets[0].addresses[0].ip}' 2>/dev/null)" ] && break; sleep 1; done
  - id_key: selector-bug
    title: Find out why broken-svc has no endpoints and fix it
    points: 25
    is_stateful: true
    description: |
      The service `broken-svc` was meant to reach the `backend` pods on port 8080, but clients get connection errors. Investigate with `kubectl get endpoints broken-svc`, `kubectl describe service broken-svc` and `kubectl get pods --show-labels`, then fix the service so that it has both backend pods as endpoints.

      Its port must stay `80` to `8080`.
    verification_script: |
      #!/bin/bash
      s=$(kubectl get service broken-svc -o jsonpath='{.spec.ports[0].port}|{.spec.ports[0].targetPort}|{.spec.selector.app}' 2>/dev/null) || { echo "service broken-svc not found"; exit 1; }
      test "$s" = "80|8080|backend" || { echo "broken-svc must forward 80 to 8080 and select app=backend (port|targetPort|selector = $s)"; exit 1; }
      n=$(kubectl get endpoints broken-svc -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)
      test "$n" = 2 || { echo "broken-svc has $n endpoints, expected the 2 backend pods"; exit 1; }
    hint_context: |
      Hint 1: Compare `kubectl get service broken-svc -o wide` (the SELECTOR column) with the labels from `kubectl get pods --show-labels`.
      Hint 2: A selector that matches no pod gives an empty endpoints list and no error at all.
      Hint 3: `kubectl set selector service broken-svc app=backend`, or `kubectl edit service broken-svc`.
    explanation_context: |
      The most common reason a service does nothing is a selector that matches no pods: a typo (`backnd`), a label that was renamed, or a pod that is not ready (only ready pods are endpoints). Kubernetes does not complain because an empty selector result is valid. The debugging order never changes: does the service exist, what is its selector, which pods carry those labels (`-l`), are they ready, are the endpoints filled, and is `targetPort` the port the container really listens on.
    solution_script: |
      kubectl set selector service broken-svc app=backend
      for i in $(seq 1 20); do [ "$(kubectl get endpoints broken-svc -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)" = 2 ] && break; sleep 1; done
  - id_key: nodeport
    title: Publish the frontend on a fixed node port
    points: 25
    is_stateful: true
    description: |
      Create a service named `frontend-np` for the Deployment `frontend` (pods labelled `app=frontend`, port 80) of type `NodePort`, listening on port `80` and reachable on the node port `30080`. It must have both frontend pods as endpoints.
    verification_script: |
      #!/bin/bash
      s=$(kubectl get service frontend-np -o jsonpath='{.spec.type}|{.spec.ports[0].port}|{.spec.ports[0].nodePort}|{.spec.selector.app}' 2>/dev/null) || { echo "service frontend-np not found"; exit 1; }
      test "$s" = "NodePort|80|30080|frontend" || { echo "frontend-np must be NodePort with port 80, nodePort 30080 and selector app=frontend (type|port|nodePort|selector = $s)"; exit 1; }
      n=$(kubectl get endpoints frontend-np -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)
      test "$n" = 2 || { echo "frontend-np has $n endpoints, expected 2"; exit 1; }
    hint_context: |
      Hint 1: `kubectl expose` accepts `--type=NodePort`, but cannot choose the node port; a manifest or `kubectl create service nodeport` can.
      Hint 2: `kubectl create service nodeport frontend-np --tcp=80:80 --node-port=30080` creates the service, but its selector is `app=frontend-np`.
      Hint 3: Fix the selector afterwards with `kubectl set selector service frontend-np app=frontend`, or write the manifest yourself with `selector: {app: frontend}`.
    explanation_context: |
      Service types build on each other. ClusterIP is reachable only inside the cluster. NodePort additionally opens the same port (30000 to 32767) on every node and forwards it to the service. LoadBalancer adds a cloud load balancer in front of the node ports. Letting Kubernetes pick the node port avoids clashes, and choosing one yourself is only worth it when something outside (a firewall rule, a load balancer target) must know it. `kubectl create service` names its selector after the service, which is a classic trap: always check the endpoints.
    solution_script: |
      kubectl delete service frontend-np --ignore-not-found >/dev/null
      kubectl create service nodeport frontend-np --tcp=80:80 --node-port=30080
      kubectl set selector service frontend-np app=frontend
      for i in $(seq 1 20); do [ "$(kubectl get endpoints frontend-np -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)" = 2 ] && break; sleep 1; done
---

Pods come and go and every new pod gets a new IP address. A **service** is the stable front door: one virtual IP and name in front of whichever pods currently match a label selector. Today you create services, debug one that finds nothing, and publish one outside the cluster. The lab nodes are simulated, so you cannot send real traffic; you prove a service works by reading its endpoints, which is also the first thing to check on a real cluster.

## ClusterIP services and endpoints

A service has a **selector** (which pods), a **port** (what clients use) and a **targetPort** (where the container listens; it may be a number or a named container port). The default type, **ClusterIP**, allocates a virtual IP reachable only inside the cluster. Cluster DNS gives it the name `<service>.<namespace>.svc.cluster.local`, so other pods use `http://backend-svc` instead of an address.

```bash
kubectl expose deployment backend --name=backend-svc --port=80 --target-port=8080
kubectl get svc backend-svc -o wide
kubectl get endpoints backend-svc
```

The endpoints object is maintained by a controller: it lists the IPs of the pods that match the selector and are **ready**. Scale the Deployment to 5 and the list grows to 5; a pod that fails its readiness probe drops out of it without being restarted. Traffic goes to the endpoints in turn (kube-proxy rules on each node), which is the basic load balancing in Kubernetes.

[[lab-task:1]]

## When a service finds nothing

A service whose selector matches no ready pod is perfectly valid: it has a cluster IP, no endpoints and every connection fails. There is no event or warning, so you have to look. Work from the service to the pods:

```bash
kubectl get svc broken-svc -o wide             # note the SELECTOR
kubectl get pods -l app=backnd --show-labels   # does anything match?
kubectl get endpoints broken-svc               # <none> = nothing matched
kubectl get pods --show-labels                 # what labels exist?
```

The usual causes: a typo in the selector or the label, a selector that points at labels on the Deployment object instead of the pod template, pods that are not ready, or a `targetPort` that does not match the container port (endpoints exist but connections are refused). Fix the selector with `kubectl set selector` or `kubectl edit`; the endpoints refill within a second.

[[lab-task:2]]

## NodePort, LoadBalancer and headless services

The type decides who can reach the service:

- **ClusterIP**: inside the cluster only.
- **NodePort**: also opens a port in the range 30000 to 32767 on every node. Simple, but each service needs its own port and clients must know a node address.
- **LoadBalancer**: asks the cloud provider for an external load balancer that forwards to the node ports (it stays pending where there is no cloud integration).
- **Headless** (`clusterIP: None`): no virtual IP; DNS returns the pod addresses directly. StatefulSets use it so that each replica gets its own name.

```bash
kubectl create service nodeport frontend-np --tcp=80:80 --node-port=30080
kubectl set selector service frontend-np app=frontend
```

For HTTP in production an Ingress (or the newer Gateway API) shares one external address among many services, with routing by host and path. The controller behind it is an add-on, not part of Kubernetes itself.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d33-q1", "type": "mcq",
    "prompt": "A service exists, `kubectl get endpoints` shows `<none>`, and the pods are Running. What is the most likely cause?",
    "options": [
      {"id": "a", "text": "The service selector does not match the labels of the pods, or the pods are not ready"},
      {"id": "b", "text": "The service type must be NodePort"},
      {"id": "c", "text": "The cluster has run out of IP addresses"},
      {"id": "d", "text": "Endpoints only appear after the first request"}
    ],
    "correct": "a",
    "explanation": "Endpoints are the ready pods that match the selector. Empty endpoints with healthy pods almost always means the selector and the pod labels differ." },
  { "id": "d33-q2", "type": "mcq",
    "prompt": "Clients connect to the service port 80, but the container listens on 3000. Which field must hold 3000?",
    "options": [
      {"id": "a", "text": "targetPort"},
      {"id": "b", "text": "nodePort"},
      {"id": "c", "text": "port"},
      {"id": "d", "text": "clusterIP"}
    ],
    "correct": "a",
    "explanation": "`port` is the service's own port, `targetPort` the port on the pod. A wrong targetPort gives endpoints but refused connections." }
] }
```
