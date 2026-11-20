Create a pod `safe-pod` in `team-a` (image `nginxinc/nginx-unprivileged:1.27`) that is accepted by the restricted policy. It must:
- run as non-root (`runAsNonRoot: true`, `runAsUser: 101`)
- use `seccompProfile.type: RuntimeDefault`
- set `allowPrivilegeEscalation: false`
- drop `ALL` capabilities
