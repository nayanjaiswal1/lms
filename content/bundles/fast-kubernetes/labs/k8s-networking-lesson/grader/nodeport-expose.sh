#!/bin/bash
test "$(kubectl get svc frontend -o jsonpath='{.spec.type} {.spec.ports[0].port} {.spec.selector.app}')" = "NodePort 80 frontend" || exit 1
P=$(kubectl get svc frontend -o jsonpath='{.spec.ports[0].nodePort}'); [ "$P" -ge 30000 ] && [ "$P" -le 32767 ]
