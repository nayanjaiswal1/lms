#!/bin/bash
test "$(kubectl get pod envpod -o jsonpath='{.spec.containers[0].envFrom[0].configMapRef.name}')" = "myconfigmap2"
