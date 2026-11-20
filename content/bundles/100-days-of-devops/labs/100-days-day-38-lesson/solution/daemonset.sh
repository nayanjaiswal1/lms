kubectl apply -n ops -f - <<'EOF'
apiVersion: apps/v1
kind: DaemonSet
metadata: {name: node-agent}
spec:
  selector: {matchLabels: {app: node-agent}}
  updateStrategy:
    type: RollingUpdate
    rollingUpdate: {maxUnavailable: 1}
  template:
    metadata: {labels: {app: node-agent}}
    spec:
      tolerations:
      - {key: dedicated, operator: Equal, value: gpu, effect: NoSchedule}
      containers:
      - {name: agent, image: "busybox:1.36", command: [sleep, "3600"]}
EOF
for i in $(seq 1 30); do [ "$(kubectl -n ops get daemonset node-agent -o jsonpath='{.status.numberReady}')" = 2 ] && break; sleep 1; done