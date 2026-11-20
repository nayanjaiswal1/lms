#!/bin/bash
test "$(kubectl get ingress appingress -o jsonpath='{.spec.rules[0].host} {.spec.rules[0].http.paths[*].backend.service.name}')" = "webapp.com bluesvc greensvc"
