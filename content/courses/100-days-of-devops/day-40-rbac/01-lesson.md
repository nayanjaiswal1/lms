---
kind: lesson
id_key: 100-days/day-40/lesson
course: 100-days-of-devops
section: day-40-rbac
section_title: "Day 40: RBAC"
section_position: 47
title: "Day 40: Roles, bindings and service accounts (RBAC)"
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
  tasks:
  - id_key: role-binding
    title: Give a CI service account just enough rights in one namespace
    points: 25
    is_stateful: true
    description: |
      The pipeline deploys applications into the namespace `apps`. Create there:

      1. the ServiceAccount `ci-deployer`
      2. the Role `deployer` that allows exactly: `get`, `list`, `watch`, `create`, `update` and `patch` on `deployments` (API group `apps`), and `get`, `list` and `watch` on `pods`
      3. the RoleBinding `ci-deployer-binding` that binds the Role to the service account

      The account must not be able to delete anything, read Secrets, or do anything outside `apps`. Do not use wildcards.
    verification_script: |
      # RBAC evaluator: this cluster does not enforce RBAC, so compute what the stored Roles and bindings grant.
      R='{{range .items}}{{$k := .kind}}{{$ns := or .metadata.namespace ""}}{{$n := .metadata.name}}{{range .rules}}R|{{$k}}|{{$ns}}|{{$n}}|{{range .apiGroups}}<{{.}}>{{end}}|{{range .resources}}<{{.}}>{{end}}|{{range .verbs}}<{{.}}>{{end}}|{{range .resourceNames}}<{{.}}>{{end}}
      {{end}}{{end}}'
      B='{{range .items}}{{$k := .kind}}{{$ns := or .metadata.namespace ""}}{{$n := .metadata.name}}{{$rk := .roleRef.kind}}{{$rn := .roleRef.name}}{{range .subjects}}B|{{$k}}|{{$ns}}|{{$n}}|{{$rk}}|{{$rn}}|{{.kind}}|{{or .namespace ""}}|{{.name}}
      {{end}}{{end}}'
      DUMP=$({ kubectl get roles,clusterroles -A -o go-template="$R"; kubectl get rolebindings,clusterrolebindings -A -o go-template="$B"; } 2>/dev/null)
      # can SUBJECT VERB GROUP RESOURCE NAMESPACE [RESOURCENAME]; SUBJECT is sa/NAMESPACE/NAME, user/NAME or group/NAME
      can() {
        printf '%s\n' "$DUMP" | awk -F'|' -v subj="$1" -v verb="$2" -v grp="$3" -v res="$4" -v ns="$5" -v rn="$6" '
          function has(set, x) { return index(set, "<" x ">") > 0 }
          BEGIN { split(subj, s, "/"); sk = s[1]; if (sk == "sa") { sns = s[2]; sname = s[3] } else sname = s[2] }
          $1 == "R" { nr[$2 "|" $3 "|" $4]++; i = nr[$2 "|" $3 "|" $4]; rg[$2 "|" $3 "|" $4, i] = $5; rr[$2 "|" $3 "|" $4, i] = $6; rv[$2 "|" $3 "|" $4, i] = $7; rx[$2 "|" $3 "|" $4, i] = $8 }
          $1 == "B" { nb++; bk[nb] = $2; bns[nb] = $3; brk[nb] = $5; brn[nb] = $6; sk2[nb] = $7; sn2[nb] = $8; sm2[nb] = $9 }
          END {
            for (b = 1; b <= nb; b++) {
              m = 0
              if (sk == "sa") {
                if (sk2[b] == "ServiceAccount" && sn2[b] == sns && sm2[b] == sname) m = 1
                if (sk2[b] == "Group" && (sm2[b] == "system:serviceaccounts" || sm2[b] == "system:serviceaccounts:" sns || sm2[b] == "system:authenticated")) m = 1
              } else if (sk == "user") {
                if ((sk2[b] == "User" && sm2[b] == sname) || (sk2[b] == "Group" && sm2[b] == "system:authenticated")) m = 1
              } else {
                if (sk2[b] == "Group" && (sm2[b] == sname || sm2[b] == "system:authenticated")) m = 1
              }
              if (!m) continue
              if (bk[b] == "RoleBinding" && (bns[b] == "" || bns[b] != ns)) continue
              key = (brk[b] == "Role") ? "Role|" bns[b] "|" brn[b] : "ClusterRole||" brn[b]
              for (i = 1; i <= nr[key]; i++) {
                if (!(has(rv[key, i], verb) || has(rv[key, i], "*"))) continue
                if (!(has(rg[key, i], grp) || has(rg[key, i], "*"))) continue
                if (!(has(rr[key, i], res) || has(rr[key, i], "*"))) continue
                if (rx[key, i] != "" && (rn == "" || !has(rx[key, i], rn))) continue
                found = 1
              }
            }
            exit found ? 0 : 1
          }'
      }
      # want / deny assert that a permission is granted or refused, and exit 1 with a message otherwise
      where() { [ -n "$1" ] && echo "in namespace $1" || echo "cluster-wide"; }
      want() { can "$@" || { echo "$1 should be allowed to $2 $4 $(where "$5")"; exit 1; }; }
      deny() { ! can "$@" || { echo "$1 must NOT be allowed to $2 $4 $(where "$5")"; exit 1; }; }
      me=sa/apps/ci-deployer
      kubectl -n apps get serviceaccount ci-deployer >/dev/null 2>&1 || { echo "ServiceAccount ci-deployer not found in apps"; exit 1; }
      for v in get list watch create update patch; do want $me $v apps deployments apps; done
      for v in get list watch; do want $me $v "" pods apps; done
      deny $me delete apps deployments apps
      deny $me delete "" pods apps
      deny $me create "" pods apps
      deny $me get "" secrets apps
      deny $me list "" secrets apps
      deny $me get apps deployments team-x
      deny $me get apps deployments ""
      deny $me update apps deployments/scale apps
      printf '%s\n' "$DUMP" | grep -E '^R\|Role\|apps\|deployer\|' | grep -q '<\*>' && { echo "the Role deployer must not use wildcards"; exit 1; }
      printf '%s\n' "$DUMP" | grep -qE '^B\|RoleBinding\|apps\|ci-deployer-binding\|Role\|deployer\|ServiceAccount\|apps\|ci-deployer$' || { echo "RoleBinding ci-deployer-binding must bind Role deployer to ServiceAccount apps/ci-deployer"; exit 1; }
    hint_context: |
      Hint 1: `kubectl -n apps create serviceaccount ci-deployer`, then `kubectl -n apps create role deployer --verb=... --resource=...`. The `--resource` flag takes `deployments.apps` (resource and group) and `pods`.
      Hint 2: One Role can hold several rules: one for `apiGroups: [apps]` with resources `[deployments]`, one for `apiGroups: [""]` (the core group) with resources `[pods]`. Verbs are listed per rule.
      Hint 3: `kubectl -n apps create rolebinding ci-deployer-binding --role=deployer --serviceaccount=apps:ci-deployer`. The service account is written `namespace:name`.
    explanation_context: |
      RBAC is additive: a Role is a list of allow rules (verbs on resources in API groups), a RoleBinding attaches that list to subjects (users, groups, service accounts) inside one namespace, and there is no deny rule: whatever is not granted is refused. Everything beyond the three objects follows from that. Nothing outside `apps` is granted because the binding is namespaced, `delete` and Secrets are absent because they are not listed, and subresources such as `deployments/scale` are separate resources that need their own entry. A pipeline that only needs to roll out workloads should hold exactly this, never a broad built-in role: a leaked CI token then cannot read credentials or wipe the namespace.
    solution_script: |
      kubectl apply -n apps -f - <<'EOF'
      apiVersion: v1
      kind: ServiceAccount
      metadata: {name: ci-deployer}
      ---
      apiVersion: rbac.authorization.k8s.io/v1
      kind: Role
      metadata: {name: deployer}
      rules:
      - apiGroups: ["apps"]
        resources: ["deployments"]
        verbs: ["get", "list", "watch", "create", "update", "patch"]
      - apiGroups: [""]
        resources: ["pods"]
        verbs: ["get", "list", "watch"]
      ---
      apiVersion: rbac.authorization.k8s.io/v1
      kind: RoleBinding
      metadata: {name: ci-deployer-binding}
      roleRef: {apiGroup: rbac.authorization.k8s.io, kind: Role, name: deployer}
      subjects:
      - {kind: ServiceAccount, name: ci-deployer, namespace: apps}
      EOF
  - id_key: cluster-role
    title: Grant a group read-only access to cluster-wide resources
    points: 25
    is_stateful: true
    description: |
      The group `auditors` needs to look at the cluster itself. Create:

      1. a ClusterRole `cluster-reader` that allows `get`, `list` and `watch` on `nodes` and `namespaces` (core API group)
      2. a ClusterRoleBinding `auditors-cluster-reader` that binds it to the **group** `auditors`

      Auditors must not be able to change or delete anything, and must not read Pods or Secrets anywhere.
    verification_script: |
      # RBAC evaluator: this cluster does not enforce RBAC, so compute what the stored Roles and bindings grant.
      R='{{range .items}}{{$k := .kind}}{{$ns := or .metadata.namespace ""}}{{$n := .metadata.name}}{{range .rules}}R|{{$k}}|{{$ns}}|{{$n}}|{{range .apiGroups}}<{{.}}>{{end}}|{{range .resources}}<{{.}}>{{end}}|{{range .verbs}}<{{.}}>{{end}}|{{range .resourceNames}}<{{.}}>{{end}}
      {{end}}{{end}}'
      B='{{range .items}}{{$k := .kind}}{{$ns := or .metadata.namespace ""}}{{$n := .metadata.name}}{{$rk := .roleRef.kind}}{{$rn := .roleRef.name}}{{range .subjects}}B|{{$k}}|{{$ns}}|{{$n}}|{{$rk}}|{{$rn}}|{{.kind}}|{{or .namespace ""}}|{{.name}}
      {{end}}{{end}}'
      DUMP=$({ kubectl get roles,clusterroles -A -o go-template="$R"; kubectl get rolebindings,clusterrolebindings -A -o go-template="$B"; } 2>/dev/null)
      # can SUBJECT VERB GROUP RESOURCE NAMESPACE [RESOURCENAME]; SUBJECT is sa/NAMESPACE/NAME, user/NAME or group/NAME
      can() {
        printf '%s\n' "$DUMP" | awk -F'|' -v subj="$1" -v verb="$2" -v grp="$3" -v res="$4" -v ns="$5" -v rn="$6" '
          function has(set, x) { return index(set, "<" x ">") > 0 }
          BEGIN { split(subj, s, "/"); sk = s[1]; if (sk == "sa") { sns = s[2]; sname = s[3] } else sname = s[2] }
          $1 == "R" { nr[$2 "|" $3 "|" $4]++; i = nr[$2 "|" $3 "|" $4]; rg[$2 "|" $3 "|" $4, i] = $5; rr[$2 "|" $3 "|" $4, i] = $6; rv[$2 "|" $3 "|" $4, i] = $7; rx[$2 "|" $3 "|" $4, i] = $8 }
          $1 == "B" { nb++; bk[nb] = $2; bns[nb] = $3; brk[nb] = $5; brn[nb] = $6; sk2[nb] = $7; sn2[nb] = $8; sm2[nb] = $9 }
          END {
            for (b = 1; b <= nb; b++) {
              m = 0
              if (sk == "sa") {
                if (sk2[b] == "ServiceAccount" && sn2[b] == sns && sm2[b] == sname) m = 1
                if (sk2[b] == "Group" && (sm2[b] == "system:serviceaccounts" || sm2[b] == "system:serviceaccounts:" sns || sm2[b] == "system:authenticated")) m = 1
              } else if (sk == "user") {
                if ((sk2[b] == "User" && sm2[b] == sname) || (sk2[b] == "Group" && sm2[b] == "system:authenticated")) m = 1
              } else {
                if (sk2[b] == "Group" && (sm2[b] == sname || sm2[b] == "system:authenticated")) m = 1
              }
              if (!m) continue
              if (bk[b] == "RoleBinding" && (bns[b] == "" || bns[b] != ns)) continue
              key = (brk[b] == "Role") ? "Role|" bns[b] "|" brn[b] : "ClusterRole||" brn[b]
              for (i = 1; i <= nr[key]; i++) {
                if (!(has(rv[key, i], verb) || has(rv[key, i], "*"))) continue
                if (!(has(rg[key, i], grp) || has(rg[key, i], "*"))) continue
                if (!(has(rr[key, i], res) || has(rr[key, i], "*"))) continue
                if (rx[key, i] != "" && (rn == "" || !has(rx[key, i], rn))) continue
                found = 1
              }
            }
            exit found ? 0 : 1
          }'
      }
      # want / deny assert that a permission is granted or refused, and exit 1 with a message otherwise
      where() { [ -n "$1" ] && echo "in namespace $1" || echo "cluster-wide"; }
      want() { can "$@" || { echo "$1 should be allowed to $2 $4 $(where "$5")"; exit 1; }; }
      deny() { ! can "$@" || { echo "$1 must NOT be allowed to $2 $4 $(where "$5")"; exit 1; }; }
      me=group/auditors
      for r in nodes namespaces; do for v in get list watch; do want $me $v "" $r ""; done; done
      for v in create update patch delete; do deny $me $v "" nodes ""; deny $me $v "" namespaces ""; done
      deny $me get "" pods apps
      deny $me list "" pods ""
      deny $me get "" secrets apps
      deny $me get "" secrets kube-system
      printf '%s\n' "$DUMP" | grep -qE '^B\|ClusterRoleBinding\|\|auditors-cluster-reader\|ClusterRole\|cluster-reader\|Group\|\|auditors$' || { echo "ClusterRoleBinding auditors-cluster-reader must bind ClusterRole cluster-reader to the Group auditors"; exit 1; }
      deny group/other get "" nodes ""
    hint_context: |
      Hint 1: `nodes` and `namespaces` are cluster-scoped, so a namespaced Role and RoleBinding cannot grant them: use a ClusterRole and a ClusterRoleBinding.
      Hint 2: `kubectl create clusterrole cluster-reader --verb=get,list,watch --resource=nodes,namespaces`, then `kubectl create clusterrolebinding auditors-cluster-reader --clusterrole=cluster-reader --group=auditors`.
      Hint 3: The subject kind is `Group` with name `auditors` and apiGroup `rbac.authorization.k8s.io`. The group name comes from your identity provider or certificates; Kubernetes has no Group objects.
    explanation_context: |
      Some resources do not live in a namespace (nodes, namespaces themselves, persistent volumes, cluster roles), so only a cluster-wide grant can reach them: a ClusterRole holds the rules and a ClusterRoleBinding attaches it to subjects for the whole cluster. The same ClusterRole can also be bound inside one namespace with an ordinary RoleBinding, which limits it to that namespace: a handy way to define a rule set once and hand it out in pieces. Groups are not objects in Kubernetes: they arrive with the identity (a certificate organisation, an OIDC claim), so binding to a group gives access to everyone the identity provider puts in it, with no change to the cluster when people join or leave.
    solution_script: |
      kubectl apply -f - <<'EOF'
      apiVersion: rbac.authorization.k8s.io/v1
      kind: ClusterRole
      metadata: {name: cluster-reader}
      rules:
      - apiGroups: [""]
        resources: ["nodes", "namespaces"]
        verbs: ["get", "list", "watch"]
      ---
      apiVersion: rbac.authorization.k8s.io/v1
      kind: ClusterRoleBinding
      metadata: {name: auditors-cluster-reader}
      roleRef: {apiGroup: rbac.authorization.k8s.io, kind: ClusterRole, name: cluster-reader}
      subjects:
      - {kind: Group, name: auditors, apiGroup: rbac.authorization.k8s.io}
      EOF
  - id_key: fix-binding
    title: Find out why the reporting account cannot read pods
    points: 25
    is_stateful: true
    description: |
      The service account `reporter` in the namespace `reports` should be able to `get`, `list` and `watch` Pods in `reports` through the Role `pod-reader` and the RoleBinding `reporter-binding`, but the team says it gets "forbidden". There are **two** mistakes in the existing objects. Find and fix them (edit or recreate those objects; do not add a new, broader grant).

      When fixed, `reporter` can read Pods in `reports` only: no Secrets, no write access, nothing in other namespaces.
    verification_script: |
      # RBAC evaluator: this cluster does not enforce RBAC, so compute what the stored Roles and bindings grant.
      R='{{range .items}}{{$k := .kind}}{{$ns := or .metadata.namespace ""}}{{$n := .metadata.name}}{{range .rules}}R|{{$k}}|{{$ns}}|{{$n}}|{{range .apiGroups}}<{{.}}>{{end}}|{{range .resources}}<{{.}}>{{end}}|{{range .verbs}}<{{.}}>{{end}}|{{range .resourceNames}}<{{.}}>{{end}}
      {{end}}{{end}}'
      B='{{range .items}}{{$k := .kind}}{{$ns := or .metadata.namespace ""}}{{$n := .metadata.name}}{{$rk := .roleRef.kind}}{{$rn := .roleRef.name}}{{range .subjects}}B|{{$k}}|{{$ns}}|{{$n}}|{{$rk}}|{{$rn}}|{{.kind}}|{{or .namespace ""}}|{{.name}}
      {{end}}{{end}}'
      DUMP=$({ kubectl get roles,clusterroles -A -o go-template="$R"; kubectl get rolebindings,clusterrolebindings -A -o go-template="$B"; } 2>/dev/null)
      # can SUBJECT VERB GROUP RESOURCE NAMESPACE [RESOURCENAME]; SUBJECT is sa/NAMESPACE/NAME, user/NAME or group/NAME
      can() {
        printf '%s\n' "$DUMP" | awk -F'|' -v subj="$1" -v verb="$2" -v grp="$3" -v res="$4" -v ns="$5" -v rn="$6" '
          function has(set, x) { return index(set, "<" x ">") > 0 }
          BEGIN { split(subj, s, "/"); sk = s[1]; if (sk == "sa") { sns = s[2]; sname = s[3] } else sname = s[2] }
          $1 == "R" { nr[$2 "|" $3 "|" $4]++; i = nr[$2 "|" $3 "|" $4]; rg[$2 "|" $3 "|" $4, i] = $5; rr[$2 "|" $3 "|" $4, i] = $6; rv[$2 "|" $3 "|" $4, i] = $7; rx[$2 "|" $3 "|" $4, i] = $8 }
          $1 == "B" { nb++; bk[nb] = $2; bns[nb] = $3; brk[nb] = $5; brn[nb] = $6; sk2[nb] = $7; sn2[nb] = $8; sm2[nb] = $9 }
          END {
            for (b = 1; b <= nb; b++) {
              m = 0
              if (sk == "sa") {
                if (sk2[b] == "ServiceAccount" && sn2[b] == sns && sm2[b] == sname) m = 1
                if (sk2[b] == "Group" && (sm2[b] == "system:serviceaccounts" || sm2[b] == "system:serviceaccounts:" sns || sm2[b] == "system:authenticated")) m = 1
              } else if (sk == "user") {
                if ((sk2[b] == "User" && sm2[b] == sname) || (sk2[b] == "Group" && sm2[b] == "system:authenticated")) m = 1
              } else {
                if (sk2[b] == "Group" && (sm2[b] == sname || sm2[b] == "system:authenticated")) m = 1
              }
              if (!m) continue
              if (bk[b] == "RoleBinding" && (bns[b] == "" || bns[b] != ns)) continue
              key = (brk[b] == "Role") ? "Role|" bns[b] "|" brn[b] : "ClusterRole||" brn[b]
              for (i = 1; i <= nr[key]; i++) {
                if (!(has(rv[key, i], verb) || has(rv[key, i], "*"))) continue
                if (!(has(rg[key, i], grp) || has(rg[key, i], "*"))) continue
                if (!(has(rr[key, i], res) || has(rr[key, i], "*"))) continue
                if (rx[key, i] != "" && (rn == "" || !has(rx[key, i], rn))) continue
                found = 1
              }
            }
            exit found ? 0 : 1
          }'
      }
      # want / deny assert that a permission is granted or refused, and exit 1 with a message otherwise
      where() { [ -n "$1" ] && echo "in namespace $1" || echo "cluster-wide"; }
      want() { can "$@" || { echo "$1 should be allowed to $2 $4 $(where "$5")"; exit 1; }; }
      deny() { ! can "$@" || { echo "$1 must NOT be allowed to $2 $4 $(where "$5")"; exit 1; }; }
      me=sa/reports/reporter
      for v in get list watch; do want $me $v "" pods reports; done
      for v in create update patch delete; do deny $me $v "" pods reports; done
      deny $me get "" secrets reports
      deny $me get "" pods team-x
      deny $me list "" pods ""
      kubectl -n reports get role pod-reader >/dev/null 2>&1 || { echo "the Role pod-reader must still exist"; exit 1; }
      printf '%s\n' "$DUMP" | grep -qE '^B\|RoleBinding\|reports\|reporter-binding\|Role\|pod-reader\|ServiceAccount\|reports\|reporter$' || { echo "RoleBinding reporter-binding must bind Role pod-reader to ServiceAccount reports/reporter"; exit 1; }
      [ "$(printf '%s\n' "$DUMP" | grep -c '^B|ClusterRoleBinding|.*|ServiceAccount|reports|reporter$')" = 0 ] || { echo "do not add a cluster-wide binding for reporter"; exit 1; }
    hint_context: |
      Hint 1: Read the objects: `kubectl -n reports get role pod-reader -o yaml` and `kubectl -n reports get rolebinding reporter-binding -o yaml`. Compare resource names with `kubectl api-resources` and the subject with the account you want to authorise.
      Hint 2: Resources in a rule are plural, lower case names (`pods`), and a ServiceAccount subject carries the namespace the account lives in.
      Hint 3: Rules and subjects can be edited in place (`kubectl edit`), but a binding's `roleRef` cannot be changed after creation: delete and recreate the binding if that is what must change.
    explanation_context: |
      "Forbidden" with a Role and a binding that look right is nearly always one of a few typos, and none of them produces an error when the object is created, because Kubernetes only stores the rules. A resource name that is not a real resource (`pod` instead of `pods`) simply matches nothing. A service account subject without the right namespace names a different account (`default:reporter`), which does not exist, so the binding applies to nobody useful. On a real cluster `kubectl auth can-i list pods -n reports --as system:serviceaccount:reports:reporter` answers the question directly; use it every time you write a Role. Fix the objects rather than adding a broader binding: the whole point is that the account holds the smallest grant that works.
    solution_script: |
      kubectl delete clusterrolebinding reporter-all --ignore-not-found >/dev/null
      kubectl delete clusterrole everything --ignore-not-found >/dev/null
      kubectl apply -n reports -f - <<'EOF'
      apiVersion: rbac.authorization.k8s.io/v1
      kind: Role
      metadata: {name: pod-reader}
      rules:
      - apiGroups: [""]
        resources: ["pods"]
        verbs: ["get", "list", "watch"]
      ---
      apiVersion: rbac.authorization.k8s.io/v1
      kind: RoleBinding
      metadata: {name: reporter-binding}
      roleRef: {apiGroup: rbac.authorization.k8s.io, kind: Role, name: pod-reader}
      subjects:
      - {kind: ServiceAccount, name: reporter, namespace: reports}
      EOF
---

Authentication says who you are; authorization says what you may do. In Kubernetes the second half is **RBAC**: role-based access control, built from four objects you can read as plain data. This sandbox stores them but does not enforce them (the authorization mode is `AlwaysAllow`), so `kubectl auth can-i` answers yes to everything here. The checks compute what your Roles and bindings grant, applying the same rules the real authorizer uses.

## Roles and RoleBindings: rights inside a namespace

A **Role** is a list of rules, and each rule says: these `verbs` (`get`, `list`, `watch`, `create`, `update`, `patch`, `delete`) on these `resources` in these `apiGroups`. A **RoleBinding** attaches a Role to **subjects**: users, groups or service accounts. Both live in one namespace, and the grant only applies there.

RBAC is purely additive. There is no deny: whatever no rule allows is refused. Three details cause most mistakes: the core API group is written `""` (pods, secrets, services) while deployments are in `apps`; resources are plural lower case names; and a subresource such as `pods/log` or `deployments/scale` is a separate resource that needs its own entry.

```bash
kubectl -n apps create serviceaccount ci-deployer
kubectl -n apps create role deployer --verb=get,list --resource=pods
kubectl -n apps create rolebinding ci-deployer-binding --role=deployer --serviceaccount=apps:ci-deployer
```

A **ServiceAccount** is the identity of a workload or a pipeline, written `system:serviceaccount:<namespace>:<name>` in policies. Give each application its own, with only what it needs.

[[lab-task:1]]

## ClusterRoles and ClusterRoleBindings: rights across the cluster

Some resources have no namespace: nodes, namespaces, persistent volumes, and the RBAC objects named ClusterRole themselves. A Role cannot reach them. A **ClusterRole** has the same rules and can describe cluster-scoped resources; a **ClusterRoleBinding** grants it everywhere. Bound with an ordinary RoleBinding, the same ClusterRole applies only inside that one namespace, so you can define a rule set once and hand it out per namespace.

```bash
kubectl create clusterrole cluster-reader --verb=get,list,watch --resource=nodes,namespaces
kubectl create clusterrolebinding auditors-cluster-reader --clusterrole=cluster-reader --group=auditors
```

Users and groups are not Kubernetes objects. They come from the certificate subject, an OIDC token or the cloud provider's identity, and a binding names them as plain strings. Binding to a group means that adding a person to the group in the identity provider grants access without touching the cluster.

[[lab-task:2]]

## Debugging "forbidden"

RBAC objects are validated for shape, never for meaning. A rule for the resource `pod` (it is `pods`), a binding that names `default:reporter` instead of `reports:reporter`, or a verb spelled wrongly is accepted and silently grants nothing. The fastest way to find out is to ask the API as the account:

```bash
kubectl auth can-i list pods -n reports --as system:serviceaccount:reports:reporter
kubectl auth can-i --list -n reports --as system:serviceaccount:reports:reporter
```

On a real cluster this is the first command to run, and the one to run after every change. Here you read the objects instead: `kubectl get role,rolebinding -n reports -o yaml`. Remember that the `roleRef` of a binding is immutable: to point a binding at another Role, delete and recreate it.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d40-q1", "type": "mcq",
    "prompt": "A team needs to read Nodes. They created a Role with `resources: [nodes]` and a RoleBinding in their namespace, and still get forbidden. Why?",
    "options": [
      {"id": "a", "text": "Nodes are cluster-scoped: a namespaced Role and RoleBinding cannot grant them, a ClusterRole with a ClusterRoleBinding is needed"},
      {"id": "b", "text": "The Role needs the verb `all`"},
      {"id": "c", "text": "Nodes can only be read by the cluster-admin"},
      {"id": "d", "text": "RoleBindings only work for users, not for groups"}
    ],
    "correct": "a",
    "explanation": "A namespaced grant cannot reach a resource that has no namespace. The Role is stored without error but matches nothing." },
  { "id": "d40-q2", "type": "mcq",
    "prompt": "An account is bound to one Role that allows `get` on pods and another that allows `delete` on pods. How do the two combine?",
    "options": [
      {"id": "a", "text": "The account may do both: grants are added together"},
      {"id": "b", "text": "The more restrictive Role wins"},
      {"id": "c", "text": "Only the first Role bound is used"},
      {"id": "d", "text": "The account may do neither, because the Roles conflict"}
    ],
    "correct": "a",
    "explanation": "RBAC has no deny rules, so the effective rights are the union of every rule from every binding that applies to the subject." },
  { "id": "d40-q3", "type": "mcq",
    "prompt": "You need to point an existing RoleBinding at a different Role. What is the correct way?",
    "options": [
      {"id": "a", "text": "Delete the binding and create it again: roleRef cannot be changed on an existing binding"},
      {"id": "b", "text": "kubectl edit the roleRef field"},
      {"id": "c", "text": "kubectl patch the Role's name"},
      {"id": "d", "text": "It cannot be done, create a new namespace"}
    ],
    "correct": "a",
    "explanation": "roleRef is immutable on purpose: otherwise whoever may edit a binding could silently change which rights it hands out. Subjects can be edited." }
] }
```
