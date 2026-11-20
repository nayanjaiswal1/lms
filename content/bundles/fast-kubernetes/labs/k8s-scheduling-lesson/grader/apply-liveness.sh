#!/bin/bash
kubectl get pod liveness-http -o jsonpath='{.spec.containers[0].livenessProbe.httpGet.path}' | grep -qx /healthz || exit 1
kubectl get pod liveness-exec -o jsonpath='{.spec.containers[0].livenessProbe.exec.command[1]}' | grep -qx /tmp/healthy || exit 1
kubectl get pod goproxy -o jsonpath='{.spec.containers[0].livenessProbe.tcpSocket.port}' | grep -qx 8080
