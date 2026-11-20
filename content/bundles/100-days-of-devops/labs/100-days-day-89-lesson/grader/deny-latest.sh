D=/home/labuser/work/day-89
P="$D/policy/images.rego"
[ -s "$P" ] || { echo "policy/images.rego not found"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; mkdir "$T/c"; FAILS=0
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

good_image(image) if contains(image, "@sha256:")
good_image(image) if {
	parts := split(image, "/")
	last := parts[count(parts) - 1]
	contains(last, ":")
	not endswith(last, ":latest")
}

deny contains msg if {
	some c in containers
	not good_image(c.image)
	msg := sprintf("%s: image %q needs a version tag or digest, not latest", [input.metadata.name, c.image])
}
REF
Z=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
dep untagged nginx; echo "image without a tag" > "$T/d_untagged"
dep latest nginx:latest; echo "the latest tag" > "$T/d_latest"
dep tagged nginx:1.27; dep portreg registry.example.test:5000/app:v2; echo "a registry with a port and a tag" > "$T/d_portreg"
dep portlatest localhost:5000/app:latest; echo "latest on a registry with a port" > "$T/d_portlatest"
dep portbare localhost:5000/app; echo "a registry with a port but no tag" > "$T/d_portbare"
dep digest nginx@sha256:$Z; echo "pinned by digest" > "$T/d_digest"
dep tagdigest nginx:1.27@sha256:$Z
init initbad busybox; echo "an initContainer without a tag" > "$T/d_initbad"
init initgood busybox:1.36
pod podlatest redis:latest; echo "a bare Pod with latest" > "$T/d_podlatest"
pod podgood redis:7
diffrun "$P" "$T/ref.rego"
exit $FAILS
