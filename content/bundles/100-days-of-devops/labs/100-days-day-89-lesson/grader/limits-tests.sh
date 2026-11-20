D=/home/labuser/work/day-89
P="$D/policy/resources.rego"; PT="$D/policy/resources_test.rego"
[ -s "$P" ] || { echo "policy/resources.rego not found"; exit 1; }
[ -s "$PT" ] || { echo "policy/resources_test.rego not found"; exit 1; }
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

deny contains msg if {
	some c in containers
	some res in ["cpu", "memory"]
	not c.resources.limits[res]
	msg := sprintf("%s: container %s has no %s limit", [input.metadata.name, c.name, res])
}
REF
mkdir -p "$T/m"
H='package main
import rego.v1
'
printf '%sdeny := set()\n' "$H" > "$T/m/m1.rego"
printf '%sdeny contains "always" if true\n' "$H" > "$T/m/m2.rego"
sed 's/some res in \["cpu", "memory"\]/some res in ["cpu"]/' "$T/ref.rego" > "$T/m/m3.rego"
grep -v 'initContainers' "$T/ref.rego" > "$T/m/m4.rego"
sed -e 's/^pod_spec := input.spec if input.kind == "Pod"$//' "$T/ref.rego" > "$T/m/m5.rego"
# 1. the tests pass against the student's policy and there are enough of them
opa test "$P" "$PT" >"$T/ot" 2>&1 || { echo "opa test fails on your own policy:"; head -6 "$T/ot"; exit 1; }
n=$(grep -c '^test_' "$PT"); [ "$n" -ge 5 ] || { echo "write at least 5 tests (found $n)"; exit 1; }
# 2. the policy behaves like the reference
dep full registry.example.test/app:1; echo "all limits present" > "$T/d_full"
dep mem registry.example.test/app:1 mem; echo "memory limit but no cpu limit" > "$T/d_mem"
dep req registry.example.test/app:1 req; echo "requests but no limits" > "$T/d_req"
dep none registry.example.test/app:1 none; echo "no resources at all" > "$T/d_none"
dep initnolim2 registry.example.test/app:1; sed -i 's|^      containers:|      initContainers:\n      - name: init\n        image: x:1\n      containers:|' "$T/c/initnolim2.yaml"; echo "an initContainer without limits" > "$T/d_initnolim2"
pod podok y:1; pod podnolim y:1; sed -i '/resources:/,$d' "$T/c/podnolim.yaml"; echo "a Pod without limits" > "$T/d_podnolim"
diffrun "$P" "$T/ref.rego"
[ $FAILS -eq 0 ] || exit 1
# 3. the tests are good enough to catch broken policies
opa test "$T/ref.rego" "$PT" >"$T/ot" 2>&1 || { echo "your tests fail against a correct policy (do they depend on your message text? check counts, not wording):"; head -6 "$T/ot"; exit 1; }
for m in 1 2 3 4 5; do
  if opa test "$T/m/m$m.rego" "$PT" >/dev/null 2>&1; then
    case $m in 1) w="a policy that denies nothing";; 2) w="a policy that denies everything";; 3) w="a policy that forgets the memory limit";; 4) w="a policy that ignores initContainers";; 5) w="a policy that ignores bare Pods";; esac
    echo "your tests still pass against $w: add a test that catches it"; exit 1
  fi
done
