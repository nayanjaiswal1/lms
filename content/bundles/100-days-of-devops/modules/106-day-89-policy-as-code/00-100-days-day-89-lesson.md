---
kind: lesson
stable_key: 100-days/day-89/lesson
course: 100-days-of-devops
section: day-89-policy-as-code
section_title: 'Day 89: Policy as code'
section_position: 106
section_group: 'Block 9: DevSecOps (days 86 to 92)'
title: 'Day 89: Write, test and parameterise policies with Rego and conftest'
estimated_minutes: 55
source:
  - original
---

A checklist in a wiki is advice. A policy that runs on every pull request is a control. **Policy as code** writes the rules in a language a machine can evaluate, keeps them in git and tests them like software. Open Policy Agent (OPA) and its language Rego are the common choice, and `conftest` applies Rego policies to configuration files (Kubernetes YAML, Terraform, Dockerfiles).

## How Rego reads

A Rego file is a package of rules. Rules are true when all their conditions hold, and conftest looks for rules named `deny` (and `warn`) in package `main`: every message in `deny` is a failure. The input is the parsed document, available as `input`.

```rego
package main
import rego.v1

deny contains msg if {
	input.kind == "Deployment"
	input.spec.replicas < 2
	msg := sprintf("%s: use at least 2 replicas", [input.metadata.name])
}
```

```bash
conftest test -p policy manifests/*.yaml
```

A condition that refers to something undefined (a missing field) makes the whole rule false rather than raising an error, so `not c.resources.limits.cpu` is true when the field is absent.

[[lab-task:1]]

## Testing policies

`opa test` runs every rule whose name starts with `test_`. A test replaces `input` with `with input as {...}`. Write at least one allowed and one denied case per rule, plus the awkward shapes: several containers, init containers, a different `kind`.

```rego
test_replicas_one_is_denied if {
	count(deny) > 0 with input as {"kind": "Deployment", "metadata": {"name": "x"}, "spec": {"replicas": 1}}
}
```

[[lab-task:2]]

## Policy plus data

Rules should not contain lists that change. Put them in data files and read them as `data.<path>`. conftest loads data with `--data DIR`, and OPA bundles do the same in production. The same policy then works for every environment, and changing an allow-list is a one-line data change with its own review.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d89-q1", "type": "mcq",
    "prompt": "A Rego rule refers to input.spec.template.spec.containers, but the document is a bare Pod. What happens?",
    "options": [
      {"id": "a", "text": "The path is undefined, so the rule is not true and the Pod is not checked at all; you need a rule for the Pod shape too"},
      {"id": "b", "text": "conftest raises an error and stops"},
      {"id": "c", "text": "The Pod is rejected automatically"},
      {"id": "d", "text": "Rego converts the Pod into a Deployment"}
    ],
    "correct": "a",
    "explanation": "Undefined makes a rule silently false. That is why policy tests must include every document shape you intend to cover." },
  { "id": "d89-q2", "type": "mcq",
    "prompt": "Why run the same policy both in CI and as an admission controller in the cluster?",
    "options": [
      {"id": "a", "text": "CI gives fast feedback to the author, and admission enforces the rule for everything that reaches the cluster, including changes that skipped CI"},
      {"id": "b", "text": "They are required to be different languages"},
      {"id": "c", "text": "Admission controllers cannot read YAML"},
      {"id": "d", "text": "CI is slower than the cluster"}
    ],
    "correct": "a",
    "explanation": "Shift-left checks help people; admission control is the guarantee. Using one policy source for both avoids drift between them." }
] }
```
