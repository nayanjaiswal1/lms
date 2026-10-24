---
kind: lesson
id_key: 100-days/day-88/lesson
course: 100-days-of-devops
section: day-88-dependency-sast
section_title: "Day 88: Dependency and code scanning"
section_position: 105
title: "Day 88: Write a SAST rule, fix the code and triage dependency findings"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sec:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-88
    mkdir -p "$D/.orig" "$D/rules"
    if [ ! -e "$D/.seeded" ]; then
      mkdir -p "$D/svc"
      cat > "$D/svc/tools.py" <<'EOT'
    import subprocess


    def file_size(name):
        """Size of a file in bytes, using the wc command."""
        out = subprocess.check_output("wc -c < " + name, shell=True)
        return int(out)
    EOT
      cat > "$D/svc/config.py" <<'EOT'
    import yaml


    def load(path):
        with open(path) as fh:
            return yaml.load(fh)
    EOT
      cat > "$D/svc/auth.py" <<'EOT'
    import hashlib


    def fingerprint(token):
        """Short stable id for a token."""
        return hashlib.md5(token.encode()).hexdigest()


    def etag(data):
        return hashlib.sha1(data).hexdigest()
    EOT
      cat > "$D/svc/test_svc.py" <<'EOT'
    import hashlib, os, tempfile, unittest
    import auth, config, tools


    class Tests(unittest.TestCase):
        def test_size_with_space(self):
            with tempfile.TemporaryDirectory() as d:
                p = os.path.join(d, "a b.txt")
                open(p, "w").write("hello")
                self.assertEqual(tools.file_size(p), 5)

        def test_size_no_injection(self):
            with tempfile.TemporaryDirectory() as d:
                marker = os.path.join(d, "PWNED")
                with self.assertRaises(Exception):
                    tools.file_size("nofile; touch " + marker)
                self.assertFalse(os.path.exists(marker))

        def test_config(self):
            with tempfile.TemporaryDirectory() as d:
                p = os.path.join(d, "c.yaml")
                open(p, "w").write("a: 1\nb: [x, y]\n")
                self.assertEqual(config.load(p), {"a": 1, "b": ["x", "y"]})

        def test_config_no_code_execution(self):
            with tempfile.TemporaryDirectory() as d:
                marker = os.path.join(d, "PWNED")
                p = os.path.join(d, "c.yaml")
                open(p, "w").write('x: !!python/object/apply:os.system ["touch %s"]\n' % marker)
                with self.assertRaises(Exception):
                    config.load(p)
                self.assertFalse(os.path.exists(marker))

        def test_hashes(self):
            self.assertEqual(auth.fingerprint("tok"), hashlib.sha256(b"tok").hexdigest())
            self.assertEqual(auth.etag(b"data"), hashlib.sha256(b"data").hexdigest())


    if __name__ == "__main__":
        unittest.main()
    EOT
      printf 'Flask==1.0.2\nWerkzeug==0.14.1\necdsa==0.19.0\n' > "$D/svc/requirements.txt"
      cp -a "$D/svc" "$D/.orig/svc"
      cat > "$D/README.txt" <<'EOT'
    Day 88: svc/ is a small service with tests (cd svc && python3 -m unittest).
    Write your semgrep rules in rules/mine.yml. Semgrep must run offline:
      semgrep --config rules/mine.yml --metrics=off --disable-version-check svc
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: sast-rules
    title: Write three semgrep rules
    points: 30
    is_stateful: true
    description: |
      Static analysis (SAST) finds risky code patterns without running it. Write the file `/home/labuser/work/day-88/rules/mine.yml` with three semgrep rules for Python, using exactly these ids:

      - `no-shell-true`: any `subprocess` function called with `shell=True`
      - `unsafe-yaml-load`: `yaml.load(x)` with no loader, or with `yaml.Loader` or `yaml.UnsafeLoader`. `yaml.safe_load` and `Loader=yaml.SafeLoader` are fine.
      - `weak-hash`: calls to `hashlib.md5` or `hashlib.sha1` (any arguments)

      Each rule needs `id`, `languages`, `severity`, `message` and a pattern. The check runs your rules over code you have not seen: it must flag every bad line and nothing else.
    verification_script: |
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
    hint_context: |
      Hint 1: A rule is a YAML map under `rules:`. The simplest pattern is code with `...` for "anything": `subprocess.$F(..., shell=True, ...)`. `$F` is a metavariable that matches any name.
      Hint 2: To match several shapes use `pattern-either:` with a list of `- pattern:` items. Test a rule with `semgrep --config rules/mine.yml --metrics=off --disable-version-check svc`.
      Hint 3: `yaml.load($X)` matches a call with exactly one argument; `yaml.load($X, Loader=yaml.Loader)` matches the two-argument form. Write a small file with good and bad examples yourself and check that only the bad lines are reported.
    explanation_context: |
      SAST tools parse source into a syntax tree and match patterns against it, which is more robust than grep: they understand that `shell = True` as a plain assignment is harmless while `subprocess.run(x, shell=True)` is not. A rule that is too narrow misses real bugs, one that is too broad drowns developers in false positives and gets switched off, so rules are tested against both good and bad examples, as the check does. Teams usually start from a maintained rule pack and add their own rules for local patterns.
    solution_script: |
      D=/home/labuser/work/day-88
      mkdir -p "$D/rules"
      cat > "$D/rules/mine.yml" <<'EOT'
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
      EOT
  - id_key: sast-fix
    title: Fix the findings without breaking the tests
    points: 30
    is_stateful: true
    description: |
      The service in `/home/labuser/work/day-88/svc` has code that your three rules flag. Fix the code (do not edit `test_svc.py`):

      - `tools.file_size` must not use a shell
      - `config.load` must not run arbitrary code from a YAML file
      - `auth.fingerprint` and `auth.etag` must use SHA-256

      `cd svc && python3 -m unittest` must pass, and the check scans with `nosemgrep` comments disabled.
    verification_script: |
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
    hint_context: |
      Hint 1: Run your rules on `svc` to see the lines. Then run the tests before and after your change.
      Hint 2: A command run without a shell takes a list of arguments: `subprocess.check_output(["wc", "-c", name])`. Or avoid a subprocess: Python can read a file size by itself.
      Hint 3: `os.path.getsize(name)` for the size, `yaml.safe_load` for the config, `hashlib.sha256` for both hashes.
    explanation_context: |
      `shell=True` hands a string to `/bin/sh`, so any part an attacker controls can add commands (`x; rm -rf ...`); a list of arguments never goes through a shell. `yaml.load` without a safe loader can construct arbitrary Python objects, which means code execution from a data file. MD5 and SHA-1 are broken for security uses. Fixing the cause also fixed a plain bug: the old code failed on file names with spaces. A `nosemgrep` comment silences a rule for a line; it is for a reviewed false positive, not a way to pass the gate.
    solution_script: |
      D=/home/labuser/work/day-88/svc
      cat > "$D/tools.py" <<'EOT'
      import os


      def file_size(name):
          """Size of a file in bytes."""
          return os.path.getsize(name)
      EOT
      sed -i 's/yaml.load(fh)/yaml.safe_load(fh)/' "$D/config.py"
      sed -i 's/hashlib.md5/hashlib.sha256/; s/hashlib.sha1/hashlib.sha256/' "$D/auth.py"
  - id_key: deps-triage
    title: Upgrade the fixable packages and record the one without a fix
    points: 30
    is_stateful: true
    description: |
      Scan the dependencies of the service: `trivy fs --scanners vuln --severity HIGH,CRITICAL --skip-db-update svc`. Edit `svc/requirements.txt` so every vulnerability that has a fixed version is gone (keep the same three packages).

      One finding has no fixed version at all. Record that single decision in `svc/.trivyignore.yaml` with the trivy ignore format: the vulnerability `id`, a `statement` that explains why you accept it (25 characters or more), and an `expired_at` date between tomorrow and 120 days from now. Do not ignore anything that can be fixed.
    verification_script: |
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      ln -s /opt/trivy-cache/db "$T/db"
      trv() { trivy --cache-dir "$T" "$@"; }
      D=/home/labuser/work/day-88
      cd "$D/svc" || exit 1
      names() { sed -e 's/[=<>~!].*//' -e 's/#.*//' "$1" | tr 'A-Z' 'a-z' | sed '/^\s*$/d' | sort; }
      [ "$(names requirements.txt)" = "$(names "$D/.orig/svc/requirements.txt")" ] || { echo "keep the same three packages: upgrade them, do not remove any"; exit 1; }
      cd "$T"
      scan() { trv fs --scanners vuln --severity HIGH,CRITICAL --skip-db-update --quiet --format json "$@" 2>/dev/null; }
      scan --ignorefile /dev/null "$D/svc" > "$T/raw.json"
      python3 - "$T/raw.json" <<'PY'
      import json, sys
      d = json.load(open(sys.argv[1]))
      fixable = sorted({(v["PkgName"], v["InstalledVersion"], v["VulnerabilityID"]) for r in d.get("Results") or [] for v in r.get("Vulnerabilities") or [] if v.get("FixedVersion")})
      if fixable:
          print("fixable HIGH/CRITICAL findings remain, upgrade instead of ignoring:")
          for p, ver, c in fixable[:6]: print(" ", p, ver, c)
          sys.exit(1)
      PY
      [ $? -eq 0 ] || exit 1
      unfixed=$(python3 -c "import json;d=json.load(open('$T/raw.json'));print(' '.join(sorted({v['VulnerabilityID'] for r in d.get('Results') or [] for v in r.get('Vulnerabilities') or []})))")
      [ -n "$unfixed" ] || { echo "internal error: expected an unfixed finding"; exit 1; }
      IGN="$D/svc/.trivyignore.yaml"
      [ -s "$IGN" ] || { echo "the finding with no fix is still reported: record it in svc/.trivyignore.yaml with a statement and an expiry date"; exit 1; }
      python3 - "$IGN" "$unfixed" <<'PY'
      import sys, re, datetime
      txt = open(sys.argv[1]).read(); want = set(sys.argv[2].split())
      ids = re.findall(r"^\s*-?\s*id:\s*['\"]?([A-Za-z0-9-]+)", txt, re.M)
      if set(ids) != want:
          print("the ignore file must list exactly the findings that have no fix (%s), found: %s" % (", ".join(sorted(want)), ", ".join(ids) or "none")); sys.exit(1)
      st = re.findall(r"^\s*statement:\s*['\"]?(.+?)['\"]?\s*$", txt, re.M)
      if len(st) < len(ids) or any(len(s) < 25 for s in st):
          print("every ignored finding needs a statement of at least 25 characters explaining the decision"); sys.exit(1)
      ex = re.findall(r"^\s*expired_at:\s*['\"]?(\d{4}-\d{2}-\d{2})", txt, re.M)
      if len(ex) < len(ids):
          print("every ignored finding needs an expired_at date (YYYY-MM-DD)"); sys.exit(1)
      today = datetime.date.today()
      for e in ex:
          d = datetime.date.fromisoformat(e)
          if d <= today or d > today + datetime.timedelta(days=120):
              print("expired_at %s must be in the future and within 120 days" % e); sys.exit(1)
      PY
      [ $? -eq 0 ] || exit 1
      out=$(scan --ignorefile "$IGN" "$D/svc"); n=$(echo "$out" | python3 -c "import sys,json;d=json.load(sys.stdin);print(sum(len(r.get('Vulnerabilities') or []) for r in d.get('Results') or []))")
      [ "$n" = 0 ] || { echo "trivy still reports $n finding(s) with your ignore file"; exit 1; }
    hint_context: |
      Hint 1: Scan once and read the `Fixed Version` column. The finding with an empty one cannot be fixed by upgrading.
      Hint 2: The ignore file looks like `vulnerabilities:` then a list of `- id: CVE-...` items, each with `statement:` and `expired_at: 2026-12-31`. `date -d '+60 days' +%F` prints a date 60 days ahead.
      Hint 3: Pin `Flask==3.0.3` and `Werkzeug==3.0.6`, leave `ecdsa==0.19.0`, then ignore the remaining `CVE-2024-23342` with a statement and an expiry.
    explanation_context: |
      Triage separates what you can fix from what you must decide. Upgrade where a fix exists. Where none exists, the options are to replace the package, mitigate in code or accept the risk, and an accepted risk is written down with a reason and an expiry so it comes back for review instead of being forgotten. Blanket ignore files defeat the scanner. An expiry date turns "ignore forever" into "decide again by this date", and a reviewer can see in the diff exactly which risks the team carries.
    solution_script: |
      D=/home/labuser/work/day-88/svc
      printf 'Flask==3.0.3\nWerkzeug==3.0.6\necdsa==0.19.0\n' > "$D/requirements.txt"
      EXP=$(date -d '+60 days' +%F)
      cat > "$D/.trivyignore.yaml" <<EOT
      vulnerabilities:
        - id: CVE-2024-23342
          statement: "No fixed ecdsa release exists; used only to verify signatures, not to sign. Review again when a patch ships."
          expired_at: $EXP
      EOT
---

Your own code is one source of vulnerabilities; the libraries you import are the other, usually bigger one. Two kinds of scanner cover them. **SCA** (software composition analysis, what trivy did on day 86) matches your dependencies against known vulnerabilities. **SAST** (static application security testing, semgrep today) reads your source for dangerous patterns. Both run in CI and can fail the build. Semgrep needs no internet when you give it local rule files, as in this lab.

## Writing a SAST rule

A semgrep rule pairs a pattern written as ordinary code with a message and a severity. `...` matches any arguments, `$X` any expression. Because it matches syntax trees, formatting, line breaks and variable names do not matter.

```yaml
rules:
  - id: no-eval
    languages: [python]
    severity: ERROR
    message: eval runs arbitrary code
    pattern: eval(...)
```

```bash
semgrep --config rules/mine.yml --metrics=off --disable-version-check svc
```

A good rule is tested like code: a file of bad examples it must flag and a file of good ones it must leave alone.

[[lab-task:1]]

## Fixing findings the right way

Read each finding, understand the attack, and change the code so the problem cannot happen. Add or keep a test that proves the behaviour, then rerun the scanner. Suppressing a line with `# nosemgrep` is for a false positive that a reviewer has checked, never for convenience.

[[lab-task:2]]

## Triage dependency findings

For each finding ask: is there a fixed version, is the vulnerable code reachable in my use, and what is the cost of upgrading? Prefer upgrading. For a finding that nobody can fix yet, record a deliberate, time-limited exception next to the code, so it is reviewed in code review and expires on its own.

```yaml
# .trivyignore.yaml
vulnerabilities:
  - id: CVE-2024-23342
    statement: "No fix exists; used for verification only."
    expired_at: 2026-12-31
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d88-q1", "type": "mcq",
    "prompt": "A SAST rule flags 200 findings per build and 190 are false positives. What is the likely outcome and the right response?",
    "options": [
      {"id": "a", "text": "Developers start ignoring all findings; narrow the rule with better patterns and tests against good and bad examples"},
      {"id": "b", "text": "Nothing, more findings are always better"},
      {"id": "c", "text": "Disable the scanner for the whole repository"},
      {"id": "d", "text": "Raise every severity to CRITICAL"}
    ],
    "correct": "a",
    "explanation": "Noise destroys trust. A precise rule that people act on is worth more than a broad one they learn to skip." },
  { "id": "d88-q2", "type": "mcq",
    "prompt": "Why should an accepted vulnerability in an ignore file have an expiry date?",
    "options": [
      {"id": "a", "text": "So the decision is reviewed again when a fix or a better option may exist, instead of being forgotten"},
      {"id": "b", "text": "Because the scanner crashes on files without dates"},
      {"id": "c", "text": "Vulnerabilities disappear after 90 days"},
      {"id": "d", "text": "To make the file longer"}
    ],
    "correct": "a",
    "explanation": "Risk acceptance is a temporary decision. The expiry makes the scanner fail again on that day and forces a conscious renewal." }
] }
```
