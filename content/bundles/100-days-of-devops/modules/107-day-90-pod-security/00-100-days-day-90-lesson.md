---
kind: lesson
stable_key: 100-days/day-90/lesson
course: 100-days-of-devops
section: day-90-pod-security
section_title: 'Day 90: Pod security'
section_position: 107
section_group: 'Block 9: DevSecOps (days 86 to 92)'
title: 'Day 90: Harden a Deployment, enforce Pod Security Admission and isolate with NetworkPolicy'
estimated_minutes: 55
source:
  - original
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
