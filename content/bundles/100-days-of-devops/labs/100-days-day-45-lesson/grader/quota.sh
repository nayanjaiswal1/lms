ns=d45-batch
h=$(kubectl get quota pods-quota -n $ns -o jsonpath='{.spec.hard.pods}' 2>/dev/null) || { echo "ResourceQuota pods-quota must still exist in d45-batch"; exit 1; }
[ "$h" = 6 ] || { echo "pods-quota must allow 6 pods, it allows: $h"; exit 1; }
r=$(kubectl get pods -n $ns -l app=batch -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.status.phase}}{{"\n"}}{{end}}{{end}}' | grep -c '^Running$')
[ "$r" = 4 ] || { echo "expected 4 Running batch pods, found $r"; exit 1; }
