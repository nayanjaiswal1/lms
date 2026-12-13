---
kind: lesson
stable_key: 100-days/day-39/lesson
course: 100-days-of-devops
section: day-39-ingress-netpol
section_title: 'Day 39: Ingress and NetworkPolicy'
section_position: 46
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 39: Routing traffic in with Ingress and locking it down with NetworkPolicy'
estimated_minutes: 50
source:
  - original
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
