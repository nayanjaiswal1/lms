p() { kubectl -n prod get networkpolicy "$1" -o jsonpath="$2" 2>/dev/null; }
[ "$(p default-deny '{.spec.podSelector}|{.spec.policyTypes}|{.spec.ingress}|{.spec.egress}')" = '{}|["Ingress"]||' ] || { echo "default-deny must select all pods (podSelector: {}), have policyTypes [Ingress] and no ingress or egress rules"; exit 1; }
a=allow-frontend-to-db
[ "$(p $a '{.spec.podSelector.matchLabels}|{.spec.policyTypes}')" = '{"app":"db"}|["Ingress"]' ] || { echo "$a must select app=db and have policyTypes [Ingress]"; exit 1; }
[ "$(p $a '{.spec.ingress}')" = '[{"from":[{"podSelector":{"matchLabels":{"role":"frontend"}}}],"ports":[{"port":5432,"protocol":"TCP"}]}]' ] || { echo "$a must allow only pods with role=frontend (no namespaceSelector, no ipBlock) to TCP 5432. Found: $(p $a '{.spec.ingress}')"; exit 1; }
