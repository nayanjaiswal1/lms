#!/bin/bash
test "$(kubectl get rolebinding ci-bot-deployer -n team-a -o jsonpath='{.roleRef.kind}/{.roleRef.name} {.subjects[0].kind}/{.subjects[0].namespace}/{.subjects[0].name}')" = "Role/deployer ServiceAccount/team-a/ci-bot"
