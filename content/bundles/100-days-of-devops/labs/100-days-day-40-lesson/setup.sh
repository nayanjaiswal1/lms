#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-40
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
mkdir -p "$D"
for ns in apps reports team-x; do kubectl create namespace $ns --dry-run=client -o yaml | kubectl apply -f - >/dev/null; done
# A reporting service account that cannot read pods yet: the Role has a typo and the binding names the wrong namespace.
kubectl apply -n reports -f - >/dev/null <<'EOF'
apiVersion: v1
kind: ServiceAccount
metadata: {name: reporter}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata: {name: pod-reader}
rules:
- apiGroups: [""]
  resources: ["pod"]
  verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata: {name: reporter-binding}
roleRef: {apiGroup: rbac.authorization.k8s.io, kind: Role, name: pod-reader}
subjects:
- {kind: ServiceAccount, name: reporter, namespace: default}
EOF
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF'
Day 40. Namespaces: apps, reports, team-x.
This sandbox stores Roles and bindings but does not enforce them (authorization mode AlwaysAllow), so
`kubectl auth can-i` answers yes to everything here. The checks work out what the stored objects grant.
On a real cluster, test with: kubectl auth can-i list pods -n reports --as system:serviceaccount:reports:reporter
EOF
  touch "$D/.seeded"
fi
