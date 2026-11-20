D=/home/labuser/work/day-90
F="$D/k8s/deployment.yaml"
[ -s "$F" ] || { echo "k8s/deployment.yaml not found"; exit 1; }
kc() { kubeconform -strict -kubernetes-version 1.31.0 -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' -summary "$@"; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; mkdir "$T/p"
kc "$F" >"$T/kc" 2>&1 || { echo "the manifest is not valid Kubernetes:"; head -4 "$T/kc"; exit 1; }
python3 - "$F" "$D/.orig/deployment.yaml" <<'PY'
import sys, yaml
new = yaml.safe_load(open(sys.argv[1])); old = yaml.safe_load(open(sys.argv[2]))
def get(d):
    s = d["spec"]["template"]["spec"]
    return d["metadata"]["name"], d["metadata"]["namespace"], d["spec"]["replicas"], d["spec"]["selector"], [(c["name"], c["image"], [p["containerPort"] for p in c.get("ports", [])]) for c in s["containers"]], [(c["name"], c["image"]) for c in s.get("initContainers", [])]
try:
    if get(new) != get(old): print("keep the name, namespace, replicas, selector, images, ports and init container: only harden the security settings"); sys.exit(1)
    s = new["spec"]["template"]["spec"]
    mounts = [m for m in s["containers"][0].get("volumeMounts", []) if m.get("mountPath") == "/tmp"]
    vols = {v["name"]: v for v in s.get("volumes", [])}
    if not mounts or "emptyDir" not in vols.get(mounts[0]["name"], {}):
        print("the app writes to /tmp: with a read-only root filesystem it needs an emptyDir volume mounted at /tmp"); sys.exit(1)
except (KeyError, TypeError, IndexError):
    print("the manifest lost required fields"); sys.exit(1)
PY
[ $? -eq 0 ] || exit 1
cat > "$T/p/restricted.rego" <<'REGO'
package main
import rego.v1

pod_spec := input.spec.template.spec if input.kind == "Deployment"
pod_spec := input.spec if input.kind == "Pod"

psc := object.get(pod_spec, "securityContext", {})

all_containers contains c if some c in pod_spec.containers
all_containers contains c if some c in object.get(pod_spec, "initContainers", [])

csc(c) := object.get(c, "securityContext", {})
eff(c, key, default) := object.get(csc(c), key, object.get(psc, key, default))
seccomp(c) := t if {
	t := object.get(object.get(csc(c), "seccompProfile", object.get(psc, "seccompProfile", {})), "type", "")
}

deny contains sprintf("%s: privileged container", [c.name]) if {
	some c in all_containers
	object.get(csc(c), "privileged", false) == true
}
deny contains sprintf("%s: allowPrivilegeEscalation must be false", [c.name]) if {
	some c in all_containers
	object.get(csc(c), "allowPrivilegeEscalation", true) != false
}
deny contains sprintf("%s: must run as non-root (runAsNonRoot: true)", [c.name]) if {
	some c in all_containers
	eff(c, "runAsNonRoot", false) != true
}
deny contains sprintf("%s: runs as user 0", [c.name]) if {
	some c in all_containers
	eff(c, "runAsUser", 1) == 0
}
deny contains sprintf("%s: seccompProfile must be RuntimeDefault or Localhost", [c.name]) if {
	some c in all_containers
	not seccomp(c) in {"RuntimeDefault", "Localhost"}
}
deny contains sprintf("%s: must drop ALL capabilities", [c.name]) if {
	some c in all_containers
	not "ALL" in object.get(object.get(csc(c), "capabilities", {}), "drop", [])
}
deny contains sprintf("%s: may only add NET_BIND_SERVICE", [c.name]) if {
	some c in all_containers
	some cap in object.get(object.get(csc(c), "capabilities", {}), "add", [])
	cap != "NET_BIND_SERVICE"
}
deny contains sprintf("%s: readOnlyRootFilesystem must be true", [c.name]) if {
	some c in all_containers
	object.get(csc(c), "readOnlyRootFilesystem", false) != true
}
deny contains sprintf("host namespace %s is shared", [k]) if {
	some k in ["hostNetwork", "hostPID", "hostIPC"]
	object.get(pod_spec, k, false) == true
}
deny contains sprintf("volume %s is a hostPath", [v.name]) if {
	some v in object.get(pod_spec, "volumes", [])
	v.hostPath
}
deny contains sprintf("%s: hostPort is not allowed", [c.name]) if {
	some c in all_containers
	some p in object.get(c, "ports", [])
	p.hostPort
}
REGO
conftest test --no-color -p "$T/p" "$F" 2>&1 | grep '^FAIL' | sed 's/^FAIL - [^ ]* - main - //' > "$T/o"
if [ -s "$T/o" ]; then echo "not compliant with the restricted Pod Security Standard:"; sed 's/^/  /' "$T/o"; exit 1; fi
