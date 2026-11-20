D=/home/labuser/work/day-88
R="$D/rules/mine.yml"
[ -s "$R" ] || { echo "rules/mine.yml not found"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
mkdir -p "$T/c"
cat > "$T/c/bad1.py" <<'EOT'
import subprocess, yaml, hashlib
subprocess.run("ls " + d, shell=True)
subprocess.Popen(cmd, shell=True, stdout=None)
subprocess.check_output(c, stderr=None, shell=True)
cfg = yaml.load(text)
cfg2 = yaml.load(fh, Loader=yaml.Loader)
cfg3 = yaml.load(fh, Loader=yaml.UnsafeLoader)
a = hashlib.md5(b"x").hexdigest()
b = hashlib.sha1(data).hexdigest()
def f(p):
    return hashlib.md5(p.encode()).hexdigest()
EOT
cat > "$T/c/good1.py" <<'EOT'
import subprocess, yaml, hashlib
subprocess.run(["ls", d])
subprocess.run(cmd, shell=False)
subprocess.check_output(["wc", "-c", n])
cfg = yaml.safe_load(text)
cfg2 = yaml.load(fh, Loader=yaml.SafeLoader)
a = hashlib.sha256(b"x").hexdigest()
b = hashlib.sha512(data).hexdigest()
shell = True
md5 = "not a call"
EOT
sg() { semgrep --config "$1" --metrics=off --disable-version-check --quiet --json --no-git-ignore "$T/c" 2>"$T/err" | python3 -c "
import sys, json
d = json.load(sys.stdin)
print(json.dumps(sorted([r['check_id'].split('.')[-1], r['path'].split('/')[-1], r['start']['line']] for r in d['results']), separators=(',',':')))"; }
ref='[["no-shell-true","bad1.py",2],["no-shell-true","bad1.py",3],["no-shell-true","bad1.py",4],["unsafe-yaml-load","bad1.py",5],["unsafe-yaml-load","bad1.py",6],["unsafe-yaml-load","bad1.py",7],["weak-hash","bad1.py",8],["weak-hash","bad1.py",9],["weak-hash","bad1.py",11]]'
mine=$(sg "$R") || { echo "semgrep could not run your rules:"; head -5 "$T/err"; exit 1; }
if [ "$mine" != "$ref" ]; then
  python3 - "$ref" "$mine" <<'PY'
import json, sys
ref = {tuple(x) for x in json.loads(sys.argv[1])}; mine = {tuple(x) for x in json.loads(sys.argv[2])}
for r, f, l in sorted(ref - mine): print("missed: rule %s should flag %s line %d" % (r, f, l))
for r, f, l in sorted(mine - ref): print("false positive: rule %s flags %s line %d" % (r, f, l))
PY
  exit 1
fi
