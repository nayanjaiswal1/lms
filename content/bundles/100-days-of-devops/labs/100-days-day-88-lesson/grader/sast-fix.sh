D=/home/labuser/work/day-88
cd "$D/svc" || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cat > "$T/ref.yml" <<'REF'
rules:
  - id: no-shell-true
    languages: [python]
    severity: ERROR
    message: shell=True
    pattern: subprocess.$F(..., shell=True, ...)
  - id: unsafe-yaml-load
    languages: [python]
    severity: ERROR
    message: yaml.load
    pattern-either:
      - pattern: yaml.load($X)
      - pattern: yaml.load($X, Loader=yaml.Loader)
      - pattern: yaml.load($X, Loader=yaml.UnsafeLoader)
  - id: weak-hash
    languages: [python]
    severity: WARNING
    message: weak hash
    pattern-either:
      - pattern: hashlib.md5(...)
      - pattern: hashlib.sha1(...)
REF
semgrep --config "$T/ref.yml" --metrics=off --disable-version-check --disable-nosem --quiet --json --no-git-ignore . 2>/dev/null | python3 -c "
import sys, json
d = json.load(sys.stdin)
for r in d['results']: print('%s:%d %s' % (r['path'], r['start']['line'], r['check_id'].split('.')[-1]))" > "$T/f"
if [ -s "$T/f" ]; then echo "semgrep still finds:"; sort "$T/f" | head -8; exit 1; fi
cmp -s "$D/.orig/svc/test_svc.py" test_svc.py || { echo "do not change the tests"; exit 1; }
python3 -m unittest -q 2>&1 | tail -6 | grep -q '^OK' || { python3 -m unittest -q 2>&1 | tail -8; exit 1; }
