D=/home/labuser/work/day-89
P="$D/policy/registries.rego"
[ -s "$P" ] || { echo "policy/registries.rego not found"; exit 1; }
grep -q 'data\.' "$P" || { echo "the allowed registries must come from data (data.registries...), not be written into the policy"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; mkdir "$T/c" "$T/dA" "$T/dB" "$T/dC"; FAILS=0
# dep NAME IMAGE [LIMITS=full|mem|none|req] : write a Deployment to $T/c/NAME.yaml
dep() {
  local lim='        resources:
          limits: {cpu: 500m, memory: 256Mi}'
  case "${3:-full}" in
    mem)  lim='        resources:
          limits: {memory: 256Mi}' ;;
    req)  lim='        resources:
          requests: {cpu: 100m, memory: 64Mi}' ;;
    none) lim='' ;;
  esac
  cat > "$T/c/$1.yaml" <<EOT
apiVersion: apps/v1
kind: Deployment
metadata: {name: $1}
spec:
  replicas: 1
  selector: {matchLabels: {app: $1}}
  template:
    metadata: {labels: {app: $1}}
    spec:
      containers:
      - name: main
        image: $2
$lim
EOT
}
init() { # NAME INIT_IMAGE : Deployment with a good main container and an initContainer
  dep "$1" registry.example.test/app:1.0
  sed -i "s|^      containers:|      initContainers:\n      - name: init\n        image: $2\n        resources:\n          limits: {cpu: 100m, memory: 64Mi}\n      containers:|" "$T/c/$1.yaml"
}
pod() { # NAME IMAGE
  cat > "$T/c/$1.yaml" <<EOT
apiVersion: v1
kind: Pod
metadata: {name: $1}
spec:
  containers:
  - name: main
    image: $2
    resources:
      limits: {cpu: 500m, memory: 256Mi}
EOT
}
# expect FILE bad|good : run conftest with the given policy/data args (CT) and compare
expect() {
  conftest test --no-color $CT "$T/c/$1.yaml" >/dev/null 2>&1; rc=$?
  if [ "$2" = bad ] && [ $rc -eq 0 ]; then echo "policy should REJECT $1 ($DESC_$1)"; FAILS=1; fi
  if [ "$2" = good ] && [ $rc -ne 0 ]; then echo "policy should ACCEPT $1 ($DESC_$1)"; FAILS=1; fi
}
# diffrun STUDENT_POLICY_FILES REF_POLICY [DATA_DIR] : compare accept/reject of every file in $T/c
diffrun() {
  local sp="$1" rp="$2" dd="${3:-}" extra=""
  [ -n "$dd" ] && extra="--data $dd"
  opa check "$sp" >"$T/chk" 2>&1 || { echo "your policy does not compile:"; head -4 "$T/chk"; FAILS=1; return; }
  for f in "$T"/c/*.yaml; do
    conftest test --no-color -p "$rp" $extra "$f" >/dev/null 2>&1; r=$?
    conftest test --no-color -p "$sp" $extra "$f" >"$T/o" 2>&1; s=$?
    [ "$r" -ne 0 ] && r=1; [ "$s" -ne 0 ] && s=1
    if [ "$r" -ne "$s" ]; then
      [ "$r" = 1 ] && echo "policy should REJECT $(basename "$f") ($(sed -n 1p "$T/d_$(basename "$f" .yaml)" 2>/dev/null))" || echo "policy should ACCEPT $(basename "$f") ($(sed -n 1p "$T/d_$(basename "$f" .yaml)" 2>/dev/null))"
      FAILS=1
    fi
  done
}
cat > "$T/ref.rego" <<'REF'
package main
import rego.v1

pod_spec := input.spec.template.spec if input.kind in {"Deployment", "StatefulSet", "DaemonSet"}
pod_spec := input.spec if input.kind == "Pod"

containers contains c if some c in pod_spec.containers
containers contains c if some c in pod_spec.initContainers

allowed(image) if startswith(image, data.registries.allowed[_])

deny contains msg if {
	some c in containers
	not allowed(c.image)
	msg := sprintf("%s: image %q is not from an allowed registry", [input.metadata.name, c.image])
}
REF
echo '{"registries": {"allowed": ["registry.example.test/"]}}' > "$T/dA/r.json"
echo '{"registries": {"allowed": ["ghcr.io/acme/", "registry.example.test/"]}}' > "$T/dB/r.json"
echo '{"registries": {"allowed": ["quay.io/team/"]}}' > "$T/dC/r.json"
dep own registry.example.test/app:1; echo "image from the company registry" > "$T/d_own"
dep ghcr ghcr.io/acme/app:1; echo "image from ghcr.io/acme" > "$T/d_ghcr"
dep hub nginx:1.27; echo "a Docker Hub image" > "$T/d_hub"
dep evil registry.example.test.evil.io/app:1; echo "a look-alike registry host" > "$T/d_evil"
init initbad registry.example.test/app:1 ; sed -i 's|image: registry.example.test/app:1$|image: docker.io/library/busybox:1|;' "$T/c/initbad.yaml"; echo "an initContainer from another registry" > "$T/d_initbad"
pod podown registry.example.test/p:1
out=$(for d in dA dB dC; do diffrun "$P" "$T/ref.rego" "$T/$d"; done | sort -u)
[ -z "$out" ] || { echo "$out"; exit 1; }
