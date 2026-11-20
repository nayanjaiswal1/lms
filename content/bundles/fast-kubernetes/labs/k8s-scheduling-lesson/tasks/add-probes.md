Edit `web.yaml` so the `nginx` container has:
- a **readinessProbe**: `httpGet` on path `/` port `80`, `periodSeconds: 5`
- a **livenessProbe**: `tcpSocket` on port `80`, `initialDelaySeconds: 10`

Apply it.
