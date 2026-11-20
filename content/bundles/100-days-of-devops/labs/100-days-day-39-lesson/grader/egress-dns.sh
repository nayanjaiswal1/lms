p() { kubectl -n prod get networkpolicy web-egress -o jsonpath="$1" 2>/dev/null; }
[ "$(p '{.spec.podSelector.matchLabels}|{.spec.policyTypes}')" = '{"app":"web"}|["Egress"]' ] || { echo "web-egress must select app=web and have policyTypes [Egress]"; exit 1; }
e=$(p '{.spec.egress}')
[ -n "$e" ] || { echo "web-egress has no egress rules"; exit 1; }
has() { printf '%s' "$e" | grep -qF -- "$1"; }
has '{"ports":[{"port":8080,"protocol":"TCP"}],"to":[{"podSelector":{"matchLabels":{"app":"api"}}}]}' || { echo "allow app=api on TCP 8080 in one rule"; exit 1; }
has '"to":[{"namespaceSelector":{"matchLabels":{"kubernetes.io/metadata.name":"kube-system"}}}]}' || { echo "select kube-system by the label kubernetes.io/metadata.name for DNS"; exit 1; }
has '"port":53,"protocol":"UDP"' && has '"port":53,"protocol":"TCP"' || { echo "DNS needs UDP and TCP port 53"; exit 1; }
! has ipBlock || { echo "ipBlock would open egress to address ranges: remove it"; exit 1; }
! has '"namespaceSelector":{}' || { echo "an empty namespaceSelector matches every namespace"; exit 1; }
[ "$(printf '%s' "$e" | grep -o '"to":' | wc -l)" = 2 ] || { echo "expected exactly two egress rules (api and DNS), each with a 'to' list"; exit 1; }
