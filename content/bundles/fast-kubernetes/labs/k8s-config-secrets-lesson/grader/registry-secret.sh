#!/bin/bash
test "$(kubectl get secret regcred -o jsonpath='{.type}')" = "kubernetes.io/dockerconfigjson" || exit 1
test "$(kubectl get pod private-pod -o jsonpath='{.spec.imagePullSecrets[0].name}')" = "regcred"
