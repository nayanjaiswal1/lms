---
kind: lesson
id_key: 100-days/day-86/lesson
course: 100-days-of-devops
section: day-86-image-scanning
section_title: "Day 86: Scanning for vulnerabilities"
section_position: 103
title: "Day 86: Scan a project with trivy and fix what it finds"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sec:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-86
    mkdir -p "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      mkdir -p "$D/app"
      cat > "$D/app/requirements.txt" <<'EOT'
    requests==2.19.0
    PyYAML==5.1
    Jinja2==2.10
    EOT
      cat > "$D/app/main.py" <<'EOT'
    import requests, yaml
    from jinja2 import Template

    def render(path, name):
        cfg = yaml.safe_load(open(path))
        return Template(cfg["greeting"]).render(name=name)

    if __name__ == "__main__":
        print(render("config.yaml", "world"))
    EOT
      printf 'greeting: "Hello {{ name }}"\n' > "$D/app/config.yaml"
      cat > "$D/app/Dockerfile" <<'EOT'
    FROM python:latest
    ADD . /app
    WORKDIR /app
    RUN pip install -r requirements.txt
    EXPOSE 8000
    CMD ["python", "main.py"]
    EOT
      cp -a "$D/app" "$D/.orig/app"
      cat > "$D/README.txt" <<'EOT'
    Day 86: scan the project in app/ with trivy. The vulnerability database is
    baked into this lab, so every scan runs offline (use --skip-db-update).
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: scan-report
    title: Scan the project and save a JSON report
    points: 25
    is_stateful: true
    description: |
      The folder `/home/labuser/work/day-86/app` is a small Python service. Run `trivy` on it as a filesystem scan and write the result as JSON to `/home/labuser/work/day-86/scan.json`.

      Report only severities HIGH and CRITICAL, and only vulnerabilities that already have a fixed version available (`--ignore-unfixed`). The lab has no internet, so tell trivy not to update its database.

      The check compares your report with its own scan of the original project.
    verification_script: |
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      ln -s /opt/trivy-cache/db "$T/db"
      trv() { trivy --cache-dir "$T" "$@"; }
      D=/home/labuser/work/day-86
      [ -s "$D/scan.json" ] || { echo "scan.json not found or empty"; exit 1; }
      trv fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --quiet --format json -o "$T/ref.json" "$D/.orig/app" 2>/dev/null
      python3 - "$D/scan.json" "$T/ref.json" <<'PY'
      import json, sys
      def ids(p):
          d = json.load(open(p))
          return {(v["PkgName"], v["VulnerabilityID"], v["Severity"]) for r in d.get("Results") or [] for v in r.get("Vulnerabilities") or []}
      try:
          mine = ids(sys.argv[1])
      except Exception:
          print("scan.json is not a trivy JSON report"); sys.exit(1)
      ref = ids(sys.argv[2])
      if not ref: print("internal error: empty reference scan"); sys.exit(1)
      if mine != ref:
          print("scan.json does not match a HIGH,CRITICAL --ignore-unfixed scan of the original app (found %d findings, expected %d)" % (len(mine), len(ref))); sys.exit(1)
      PY
    hint_context: |
      Hint 1: The scanner is `trivy fs DIRECTORY`. Look at `trivy fs --help` for the flags that filter severity, hide unfixed issues and select the output format.
      Hint 2: `--severity HIGH,CRITICAL`, `--ignore-unfixed`, `--skip-db-update`, `--format json` and `-o FILE`.
      Hint 3: `trivy fs --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --format json -o scan.json app`. Run it before you change anything in `app/`.
    explanation_context: |
      A software composition scanner reads the dependency manifests of a project (here `requirements.txt`), looks every package and version up in a vulnerability database and prints the matches with a severity and the version that fixes each one. The database is a snapshot: a clean scan today says nothing about next month, so scanners run in CI on every build and on a schedule. Filtering to fixable HIGH and CRITICAL findings keeps the list actionable. The JSON report is what a pipeline would archive or feed to a dashboard.
    solution_script: |
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      ln -s /opt/trivy-cache/db "$T/db"
      trv() { trivy --cache-dir "$T" "$@"; }
      D=/home/labuser/work/day-86
      trv fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --quiet --format json -o "$D/scan.json" "$D/.orig/app"
  - id_key: upgrade
    title: Upgrade the vulnerable packages
    points: 25
    is_stateful: true
    description: |
      Read `scan.json` (for example `jq -r '.Results[].Vulnerabilities[] | [.PkgName, .InstalledVersion, .FixedVersion] | @tsv' scan.json`) and edit `app/requirements.txt` so a fresh scan finds no fixable HIGH or CRITICAL vulnerability.

      Keep the same three packages, each pinned as `name==version`. Do not delete packages, and do not hide findings with an ignore file: the check scans with ignore files disabled.
    verification_script: |
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      ln -s /opt/trivy-cache/db "$T/db"
      trv() { trivy --cache-dir "$T" "$@"; }
      D=/home/labuser/work/day-86
      R="$D/app/requirements.txt"
      [ -f "$R" ] || { echo "app/requirements.txt is missing"; exit 1; }
      names() { sed -e 's/[=<>~!].*//' -e 's/#.*//' "$1" | tr 'A-Z' 'a-z' | sed '/^\s*$/d' | sort; }
      [ "$(names "$R")" = "$(names "$D/.orig/app/requirements.txt")" ] || { echo "the set of packages changed: upgrade them, do not remove or add any"; exit 1; }
      grep -qvE '^[A-Za-z0-9_.-]+==[0-9][A-Za-z0-9.+-]*\s*$' "$R" && { echo "every line must stay a pin of the form name==version"; exit 1; }
      cd "$T"
      if ! trv fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --ignorefile /dev/null --exit-code 1 --quiet "$D/app" >"$T/out" 2>&1; then
        echo "trivy still reports HIGH/CRITICAL fixable vulnerabilities:"; trv fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --ignorefile /dev/null --quiet --format json "$D/app" 2>/dev/null | python3 -c "import sys,json;d=json.load(sys.stdin);[print(' ',v['PkgName'],v['InstalledVersion'],'fixed in',v['FixedVersion']) for r in d.get('Results') or [] for v in r.get('Vulnerabilities') or []]" | sort -u | head
        exit 1
      fi
    hint_context: |
      Hint 1: The `FixedVersion` column lists the releases that contain the fix. A higher version of the same package is the fix.
      Hint 2: You may jump further than the first fixed version; newer releases of these packages exist. Pin an exact version for each of the three packages.
      Hint 3: Edit the three lines to something like `requests==2.32.3`, `PyYAML==6.0.1`, `Jinja2==3.1.4`, then rerun the scan from the first task on `app` to confirm it is clean.
    explanation_context: |
      The durable fix for a vulnerable dependency is upgrading it. Pinning exact versions keeps builds reproducible and makes a scan meaningful, because the scanner reports on exactly what will be installed. Ignoring a finding is a decision with an owner and an expiry date (day 88), not a way to get a green build. After an upgrade you rerun the tests, since major versions can change behaviour, then rescan to prove the finding is gone.
    solution_script: |
      D=/home/labuser/work/day-86
      printf 'requests==2.32.3\nPyYAML==6.0.1\nJinja2==3.1.4\n' > "$D/app/requirements.txt"
  - id_key: dockerfile
    title: Fix the Dockerfile misconfigurations
    points: 25
    is_stateful: true
    description: |
      Scanners also read configuration. `trivy config app` reports problems in `app/Dockerfile`. Fix the file so that:

      - the base image has a specific version tag (keep a `python:3...` image), not `latest`
      - `COPY` is used instead of `ADD`
      - the container does not run as root: create a user and switch to it with `USER`
      - a `HEALTHCHECK` instruction exists

      The image must still copy the app, install the requirements and start `main.py` with `CMD`. Inline ignore comments do not count. (The check here uses a small policy that encodes these four rules, because a full `trivy config` run is too slow for the check.)
    verification_script: |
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
    hint_context: |
      Hint 1: Run `trivy config --severity LOW,MEDIUM,HIGH,CRITICAL app` to see the four problems with their IDs. `trivy config` loads many rules, so it takes a few seconds.
      Hint 2: A user is created with `RUN useradd ...` and used with `USER name`. `HEALTHCHECK CMD command` takes any command that exits 0 when the app is fine.
      Hint 3: Use `FROM python:3.12-slim`, `RUN useradd --uid 10001 --create-home app`, `COPY --chown=app:app . /app`, `USER app` and a `HEALTHCHECK CMD python -c "import sys; sys.exit(0)"`, keeping `WORKDIR`, `RUN pip install -r requirements.txt`, `EXPOSE` and `CMD`.
    explanation_context: |
      A container that runs as root turns any application flaw into root inside the container, and with a weak runtime into more. A moving `latest` tag makes builds unrepeatable and silently changes what you scan. `ADD` can fetch URLs and unpack archives, so `COPY` is the safe default. A health check lets the platform restart a broken container. Configuration scanners such as `trivy config` apply hundreds of rules like these to Dockerfiles, Kubernetes manifests and Terraform; the same idea written as your own policy is day 89.
    solution_script: |
      D=/home/labuser/work/day-86
      cat > "$D/app/Dockerfile" <<'EOT'
      FROM python:3.12-slim
      RUN useradd --uid 10001 --create-home app
      WORKDIR /app
      COPY --chown=app:app . /app
      RUN pip install --no-cache-dir -r requirements.txt
      USER app
      EXPOSE 8000
      HEALTHCHECK CMD python -c "import sys; sys.exit(0)"
      CMD ["python", "main.py"]
      EOT
---

You cannot defend what you cannot see. A scanner turns "are we vulnerable?" into a list: which package, which version, which CVE, how severe, and which version fixes it. Today you use trivy, an open-source scanner, against a small project. The vulnerability database is baked into the lab, so scans run offline; add `--skip-db-update` when you run it by hand (the lab sets offline defaults, but being explicit shows what a CI job must do on a network without internet access).

## Scanning a project

`trivy fs DIR` walks a directory, finds dependency manifests and lock files (`requirements.txt`, `package-lock.json`, `go.mod` and many more), and reports vulnerabilities. Each finding has a CVE id, the installed version, the fixed version and a severity from LOW to CRITICAL. The scanner reports what is installed, not whether your code reaches the vulnerable function, so the severity is a starting point for judgement.

```bash
trivy fs --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update app
trivy fs --format json -o scan.json app
jq -r '.Results[].Vulnerabilities[] | [.PkgName, .InstalledVersion, .FixedVersion, .VulnerabilityID] | @tsv' scan.json
```

`--ignore-unfixed` hides findings nobody can fix yet. `--exit-code 1` makes the command fail when something is found, which is how a pipeline gate works.

[[lab-task:1]]

## Fixing: upgrade, do not hide

The list tells you what to change. Usually the fix is a newer version of the same package: pin it exactly (`name==1.2.3`), run the tests, rescan. Sometimes the fix is a major upgrade with breaking changes; sometimes the vulnerable package is only pulled in indirectly and you must upgrade its parent. When no fix exists you decide to accept, mitigate or replace the package, and you write the decision down with an expiry (day 88). What you do not do is delete the manifest line or add the finding to an ignore file to turn the build green.

[[lab-task:2]]

## Scanning configuration too

Vulnerabilities in code are one risk. Misconfiguration is the other: a container running as root, an unpinned base image, a public bucket. `trivy config DIR` checks Dockerfiles, Kubernetes manifests, Terraform and more against a rule set. Rules have ids (for Dockerfiles `DS-0001` ... ), a severity and a link that explains the fix.

```bash
trivy config --skip-check-update app
```

Fix the cause in the file rather than suppressing the rule. Some rules are easy to satisfy, and a few (like a health check) are matters of policy: your organisation decides which it enforces, which is exactly what policy as code (day 89) is for.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d86-q1", "type": "mcq",
    "prompt": "A scan of your project was clean last month and is not clean today, although nobody changed the code. What is the most likely reason?",
    "options": [
      {"id": "a", "text": "The vulnerability database now knows about vulnerabilities in packages you already use"},
      {"id": "b", "text": "The scanner has a bug that only appears on Mondays"},
      {"id": "c", "text": "Your code compiled differently"},
      {"id": "d", "text": "Severity ratings are random"}
    ],
    "correct": "a",
    "explanation": "Vulnerabilities are disclosed continuously. The same dependencies are checked against new data, so scans must repeat on a schedule, not only when the code changes." },
  { "id": "d86-q2", "type": "mcq",
    "prompt": "The pipeline fails because of a CRITICAL finding in a package for which no fixed version exists. What is the responsible response?",
    "options": [
      {"id": "a", "text": "Assess the exposure, mitigate or replace the package, and if you accept the risk record it with an owner and an expiry date"},
      {"id": "b", "text": "Delete the lock file so the scanner finds nothing"},
      {"id": "c", "text": "Lower the severity of the finding in the report"},
      {"id": "d", "text": "Turn the scan step off"}
    ],
    "correct": "a",
    "explanation": "An unfixable finding is a risk decision. Making it explicit and temporary keeps it visible; hiding it does not remove it." }
] }
```
