#!/bin/bash
test "$(kubectl get daemonset logdaemonset -o jsonpath='{.status.numberReady}')" = "2" || exit 1
kubectl get pods -l name=fluentd-elasticsearch -o jsonpath='{.items[*].spec.nodeName}' | grep -q node2
