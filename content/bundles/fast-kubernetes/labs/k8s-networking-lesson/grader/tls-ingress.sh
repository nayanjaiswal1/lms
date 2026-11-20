#!/bin/bash
test "$(kubectl get secret todo-tls -o jsonpath='{.type}')" = "kubernetes.io/tls" || exit 1
test "$(kubectl get ingress todoingress -o jsonpath='{.spec.tls[0].secretName} {.spec.tls[0].hosts[0]}')" = "todo-tls todoapp.com"
