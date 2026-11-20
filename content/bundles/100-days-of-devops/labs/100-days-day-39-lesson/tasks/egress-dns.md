The web pods (`app=web`) in `prod` may only call two things. Create the NetworkPolicy `web-egress` in `prod` with policy type `Egress` only, selecting `app=web`, that allows:

- pods with the label `app=api` in the same namespace, on TCP port `8080`
- DNS: both UDP and TCP port `53` to the pods of the namespace `kube-system` (select the namespace by its automatic label `kubernetes.io/metadata.name=kube-system`)

Anything else must stay blocked: no `ipBlock`, no namespace selector that matches every namespace.
