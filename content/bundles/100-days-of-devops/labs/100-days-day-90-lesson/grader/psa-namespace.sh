D=/home/labuser/work/day-90
F="$D/k8s/namespace.yaml"
[ -s "$F" ] || { echo "k8s/namespace.yaml not found"; exit 1; }
kc() { kubeconform -strict -kubernetes-version 1.31.0 -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' -summary "$@"; }
kc "$F" >/tmp/kc.$$ 2>&1 || { echo "namespace.yaml is not valid Kubernetes:"; head -4 /tmp/kc.$$; rm -f /tmp/kc.$$; exit 1; }
rm -f /tmp/kc.$$
python3 - "$F" <<'PY'
import sys, yaml
docs = [d for d in yaml.safe_load_all(open(sys.argv[1])) if d]
if len(docs) != 1 or docs[0].get("kind") != "Namespace" or docs[0]["metadata"].get("name") != "payments":
    print("namespace.yaml must hold exactly one Namespace named payments"); sys.exit(1)
l = docs[0]["metadata"].get("labels") or {}
P = "pod-security.kubernetes.io/"
for mode in ("enforce", "audit", "warn"):
    if l.get(P + mode) != "restricted":
        print("label %s%s must be restricted (found %r)" % (P, mode, l.get(P + mode))); sys.exit(1)
if l.get(P + "enforce-version") != "v1.31":
    print("pin the enforced version: %senforce-version: v1.31 (found %r)" % (P, l.get(P + "enforce-version"))); sys.exit(1)
PY
