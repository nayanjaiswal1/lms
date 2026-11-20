D=/home/labuser/work/day-86
F="$D/app/Dockerfile"
[ -f "$F" ] || { echo "app/Dockerfile is missing"; exit 1; }
grep -qE '^FROM python:3' "$F" || { echo "keep a python:3 base image (with a real version tag)"; exit 1; }
grep -qE '^CMD \["python", "main.py"\]' "$F" || { echo "CMD must still start main.py"; exit 1; }
grep -qE '^COPY ' "$F" || { echo "the app files must still be copied into the image"; exit 1; }
grep -qi 'trivy:ignore' "$F" && { echo "inline ignore comments are not a fix"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
mkdir "$T/p"
cat > "$T/p/df.rego" <<'REGO'
package main
import rego.v1

deny contains "the base image has no tag" if {
	some i
	input[i].Cmd == "from"
	v := input[i].Value[0]
	not contains(v, "@sha256:")
	count(split(v, ":")) < 2
}
deny contains "the :latest tag is used" if {
	some i
	input[i].Cmd == "from"
	endswith(input[i].Value[0], ":latest")
}
deny contains "ADD is used where COPY would do" if {
	some i
	input[i].Cmd == "add"
}
deny contains "the image runs as root (no USER instruction)" if {
	count([i | input[i].Cmd == "user"]) == 0
}
deny contains "the last USER is root" if {
	users := [i | input[i].Cmd == "user"]
	count(users) > 0
	input[users[count(users) - 1]].Value[0] == "root"
}
deny contains "there is no HEALTHCHECK" if {
	count([i | input[i].Cmd == "healthcheck"]) == 0
}
REGO
conftest test --parser dockerfile -p "$T/p" --no-color "$F" 2>&1 | sed '/^$/d' | head -8 | grep -E '^FAIL' | sed 's/^FAIL - [^ ]* - main - /problem: /' > "$T/out"
if [ -s "$T/out" ]; then cat "$T/out"; exit 1; fi
