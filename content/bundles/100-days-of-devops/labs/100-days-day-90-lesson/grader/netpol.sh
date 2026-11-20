D=/home/labuser/work/day-90
F="$D/k8s/netpol.yaml"
[ -s "$F" ] || { echo "k8s/netpol.yaml not found"; exit 1; }
kc() { kubeconform -strict -kubernetes-version 1.31.0 -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' -summary "$@"; }
kc "$F" >/tmp/kc.$$ 2>&1 || { echo "netpol.yaml is not valid Kubernetes:"; head -4 /tmp/kc.$$; rm -f /tmp/kc.$$; exit 1; }
rm -f /tmp/kc.$$
python3 - "$F" <<'PY'
import sys, yaml, ipaddress
pols = [d for d in yaml.safe_load_all(open(sys.argv[1])) if d]
for p in pols:
    if p.get("kind") != "NetworkPolicy" or p["metadata"].get("namespace") != "payments":
        print("every document must be a NetworkPolicy in namespace payments"); sys.exit(1)
NS = {"payments": {"kubernetes.io/metadata.name": "payments"},
      "frontend": {"kubernetes.io/metadata.name": "frontend", "team": "frontend"},
      "backend": {"kubernetes.io/metadata.name": "backend", "team": "backend"},
      "kube-system": {"kubernetes.io/metadata.name": "kube-system"}}
def sel(s, labels):
    if s is None: return False
    for k, v in (s.get("matchLabels") or {}).items():
        if labels.get(k) != v: return False
    for e in s.get("matchExpressions") or []:
        k, op, vals = e["key"], e["operator"], e.get("values") or []
        if op == "In" and labels.get(k) not in vals: return False
        if op == "NotIn" and labels.get(k) in vals: return False
        if op == "Exists" and k not in labels: return False
        if op == "DoesNotExist" and k in labels: return False
    return True
def port_ok(ports, proto, port):
    if not ports: return True
    for p in ports:
        if (p.get("protocol") or "TCP") != proto: continue
        pp = p.get("port")
        if pp is None: return True
        end = p.get("endPort", pp)
        if isinstance(pp, int) and pp <= port <= end: return True
    return False
def peer_ok(peers, peer):
    if not peers: return True
    for q in peers:
        if "ipBlock" in q:
            if peer.get("ip") and ipaddress.ip_address(peer["ip"]) in ipaddress.ip_network(q["ipBlock"]["cidr"]) and not any(ipaddress.ip_address(peer["ip"]) in ipaddress.ip_network(x) for x in q["ipBlock"].get("except", [])): return True
            continue
        if peer.get("ip"): continue
        ns, pl = peer["ns"], peer["labels"]
        if "namespaceSelector" in q and "podSelector" in q:
            if sel(q["namespaceSelector"], NS[ns]) and sel(q["podSelector"], pl): return True
        elif "namespaceSelector" in q:
            if sel(q["namespaceSelector"], NS[ns]): return True
        elif "podSelector" in q:
            if ns == "payments" and sel(q["podSelector"], pl): return True
    return False
def allowed(direction, pod, peer, proto, port):
    key = "ingress" if direction == "Ingress" else "egress"
    chosen = []
    for p in pols:
        s = p["spec"]; types = s.get("policyTypes") or (["Ingress"] + (["Egress"] if s.get("egress") else []))
        if direction in types and sel(s.get("podSelector"), pod): chosen.append(s)
    if not chosen: return True
    for s in chosen:
        for r in s.get(key) or []:
            if peer_ok(r.get("from" if key == "ingress" else "to"), peer) and port_ok(r.get("ports"), proto, port): return True
    return False
api, other = {"app": "api"}, {"app": "other"}
cases = [
 ("Ingress", api, {"ns": "frontend", "labels": {"app": "web"}}, "TCP", 8080, True, "pods in a namespace labelled team=frontend must reach api on TCP 8080"),
 ("Ingress", api, {"ns": "backend", "labels": {"app": "web"}}, "TCP", 8080, False, "other namespaces must not reach api"),
 ("Ingress", api, {"ns": "frontend", "labels": {"app": "web"}}, "TCP", 9090, False, "frontend may reach only port 8080"),
 ("Ingress", api, {"ns": "payments", "labels": {"app": "web"}}, "TCP", 8080, False, "pods in the same namespace must be denied unless allowed"),
 ("Ingress", other, {"ns": "frontend", "labels": {"app": "web"}}, "TCP", 8080, False, "other pods in payments must stay closed (default deny)"),
 ("Egress", api, {"ns": "kube-system", "labels": {"k8s-app": "kube-dns"}}, "UDP", 53, True, "api must resolve DNS (UDP 53 to kube-system)"),
 ("Egress", api, {"ns": "kube-system", "labels": {"k8s-app": "kube-dns"}}, "TCP", 53, True, "api must resolve DNS (TCP 53 to kube-system)"),
 ("Egress", api, {"ns": "backend", "labels": {"app": "db"}}, "TCP", 5432, False, "egress to other namespaces must be denied"),
 ("Egress", api, {"ip": "93.184.216.34"}, "TCP", 443, False, "egress to the internet must be denied"),
 ("Egress", other, {"ns": "kube-system", "labels": {"k8s-app": "kube-dns"}}, "UDP", 53, False, "other pods get no egress at all"),
]
bad = 0
for d, pod, peer, proto, port, want, why in cases:
    if allowed(d, pod, peer, proto, port) != want:
        print(("blocked but required: " if want else "allowed but must be denied: ") + why); bad = 1
sys.exit(bad)
PY
