#!/bin/bash
C='{.spec.template.spec.containers[0]'
test "$(kubectl get deploy web -o jsonpath="$C.readinessProbe.httpGet.path}|$C.readinessProbe.httpGet.port}|$C.readinessProbe.periodSeconds}")" = "/|80|5" || exit 1
test "$(kubectl get deploy web -o jsonpath="$C.livenessProbe.tcpSocket.port}|$C.livenessProbe.initialDelaySeconds}")" = "80|10"
