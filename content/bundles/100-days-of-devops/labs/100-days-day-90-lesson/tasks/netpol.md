By default every pod can talk to every other pod. Write `k8s/netpol.yaml` (namespace `payments`, one or more NetworkPolicy documents) so that:

- everything in the namespace is denied by default, ingress and egress
- pods labelled `app: api` accept TCP 8080 only from pods in namespaces labelled `team: frontend`
- pods labelled `app: api` may send DNS queries (UDP and TCP 53) to the `kube-system` namespace, and nothing else

The check evaluates your policies against a set of connections with the NetworkPolicy rules.
