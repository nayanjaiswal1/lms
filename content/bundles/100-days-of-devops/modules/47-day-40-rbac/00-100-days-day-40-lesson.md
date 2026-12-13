---
kind: lesson
stable_key: 100-days/day-40/lesson
course: 100-days-of-devops
section: day-40-rbac
section_title: 'Day 40: RBAC'
section_position: 47
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 40: Roles, bindings and service accounts (RBAC)'
estimated_minutes: 50
source:
  - original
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
