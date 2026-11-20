ns=d45-secure
l=$(kubectl get namespace $ns -o jsonpath='{.metadata.labels.pod-security\.kubernetes\.io/enforce}' 2>/dev/null)
[ "$l" = restricted ] || { echo "the namespace must still enforce the restricted standard, it enforces: '$l'"; exit 1; }
r=$(kubectl get pods -n $ns -l app=secure -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.status.phase}}{{"\n"}}{{end}}{{end}}' | grep -c '^Running$')
[ "$r" = 2 ] || { echo "expected 2 Running secure pods, found $r"; exit 1; }
u=$(kubectl get pods -n $ns -l app=secure -o jsonpath='{.items[0].spec.securityContext.runAsNonRoot} {.items[0].spec.securityContext.seccompProfile.type}')
[ "$u" = "true RuntimeDefault" ] || { echo "pods must run as non-root with the RuntimeDefault seccomp profile, found: $u"; exit 1; }
