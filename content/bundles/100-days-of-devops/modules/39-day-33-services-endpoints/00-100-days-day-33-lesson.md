---
kind: lesson
stable_key: 100-days/day-33/lesson
course: 100-days-of-devops
section: day-33-services-endpoints
section_title: 'Day 33: Services and endpoints'
section_position: 39
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 33: Services, selectors and endpoints'
estimated_minutes: 50
source:
  - original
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
