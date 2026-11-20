kubectl apply -f cronjob.yaml
for i in $(seq 1 75); do kubectl get jobs --no-headers 2>/dev/null | grep -q '^hello-' && break; sleep 1; done
