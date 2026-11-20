#!/bin/bash
test "$(kubectl get daemonset logdaemonset -o jsonpath='{.status.numberReady}')" = "1"
