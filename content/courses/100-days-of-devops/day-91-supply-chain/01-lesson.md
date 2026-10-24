---
kind: lesson
id_key: 100-days/day-91/lesson
course: 100-days-of-devops
section: day-91-supply-chain
section_title: "Day 91: Supply chain security"
section_position: 109
title: "Day 91: Sign artifacts with cosign, pin images by digest and ship an SBOM"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sec:1
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-91
    mkdir -p "$D/.orig" "$D/release" "$D/keys" "$D/deploy"
    if [ ! -e "$D/.seeded" ]; then
      mkdir -p "$D/app"
      printf 'requests==2.19.0\nFlask==3.0.3\n' > "$D/app/requirements.txt"
      printf 'from flask import Flask\napp = Flask(__name__)\n\n@app.get("/")\ndef index():\n    return "ok"\n' > "$D/app/main.py"
      tar --sort=name --mtime='UTC 2026-01-01' --owner=0 --group=0 --numeric-owner -cf - -C "$D" app | gzip -n > "$D/release/app-1.0.tar.gz"
      cp "$D/release/app-1.0.tar.gz" "$D/.orig/app-1.0.tar.gz"
      cat > "$D/digests.txt" <<'EOT'
    # image reference -> content digest, as printed by "crane digest" on the registry
    python:3.12-slim   sha256:3f1c0a6b9e5d2a47c8b1e0f9d4a3c2b1a0e9d8c7b6a5f4e3d2c1b0a9f8e7d6c5
    python:3.11-slim   sha256:9a8b7c6d5e4f30211203f4e5d6c7b8a99a8b7c6d5e4f30211203f4e5d6c7b8a9
    nginx:1.27         sha256:5d4c3b2a190807f6e5d4c3b2a190807f6e5d4c3b2a190807f6e5d4c3b2a19080
    nginx:1.26         sha256:c0ffee00c0ffee00c0ffee00c0ffee00c0ffee00c0ffee00c0ffee00c0ffee00
    redis:7.4-alpine   sha256:7e6d5c4b3a291807e6d5c4b3a291807e6d5c4b3a291807e6d5c4b3a291807e6d
    EOT
      cp "$D/digests.txt" "$D/.orig/digests.txt"
      cat > "$D/deploy/Dockerfile" <<'EOT'
    FROM python:3.12-slim AS build
    RUN pip install --no-cache-dir -r requirements.txt

    FROM python:3.12-slim
    COPY --from=build /usr/local/lib/python3.12 /usr/local/lib/python3.12
    CMD ["python", "main.py"]
    EOT
      cat > "$D/deploy/stack.yaml" <<'EOT'
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: web}
    spec:
      selector: {matchLabels: {app: web}}
      template:
        metadata: {labels: {app: web}}
        spec:
          containers:
          - name: proxy
            image: nginx:1.27
          - name: cache
            image: redis:7.4-alpine
    EOT
      cp "$D/deploy/Dockerfile" "$D/.orig/Dockerfile"; cp "$D/deploy/stack.yaml" "$D/.orig/stack.yaml"
      cat > "$D/README.txt" <<'EOT'
    Day 91: supply chain. cosign signs and verifies without any network when you use a
    local key pair; set COSIGN_PASSWORD="" to skip the password prompt in this lab
    (use a real password outside it). Offline flags: --tlog-upload=false when signing,
    --insecure-ignore-tlog when verifying.
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: sign-blob
    title: Generate a key pair and sign the release
    points: 30
    is_stateful: true
    description: |
      `/home/labuser/work/day-91/release/app-1.0.tar.gz` is a release artifact. Generate a cosign key pair in `/home/labuser/work/day-91/keys/` (files `cosign.key` and `cosign.pub`) and sign the artifact. Write the signature to `release/app-1.0.tar.gz.sig`.

      The lab has no network, so sign without uploading to a transparency log. Use an empty password in this lab by setting `COSIGN_PASSWORD=""`. The check verifies the signature with your public key, and also proves that a modified artifact would fail to verify.
    verification_script: |
      D=/home/labuser/work/day-91
      A="$D/release/app-1.0.tar.gz"; SIG="$A.sig"; PUB="$D/keys/cosign.pub"
      [ -s "$PUB" ] || { echo "keys/cosign.pub not found: generate a key pair in keys/"; exit 1; }
      [ -s "$SIG" ] || { echo "release/app-1.0.tar.gz.sig not found"; exit 1; }
      cmp -s "$A" "$D/.orig/app-1.0.tar.gz" || { echo "the release artifact was changed: sign the original"; exit 1; }
      cosign verify-blob --key "$PUB" --signature "$SIG" --insecure-ignore-tlog "$A" >/dev/null 2>&1 || { echo "the signature does not verify against keys/cosign.pub"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cp "$A" "$T/x.tar.gz"; printf 'x' >> "$T/x.tar.gz"
      cosign verify-blob --key "$PUB" --signature "$SIG" --insecure-ignore-tlog "$T/x.tar.gz" >/dev/null 2>&1 && { echo "a modified artifact still verifies: this is not a real signature"; exit 1; }
      grep -q 'ENCRYPTED SIGSTORE PRIVATE KEY' "$D/keys/cosign.key" 2>/dev/null || { echo "keys/cosign.key (the private key) is missing"; exit 1; }
      [ -z "$(find "$D/keys/cosign.key" -perm /077)" ] || { echo "the private key must be readable by you only (chmod 600)"; exit 1; }
      [ ! -e "$D/release/cosign.key" ] || { echo "never publish the private key next to the release"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: `cosign generate-key-pair` creates `cosign.key` and `cosign.pub` in the current directory. `cosign sign-blob --help` shows how to sign a file.
      Hint 2: Signing offline: `--key cosign.key --tlog-upload=false --output-signature FILE ARTIFACT`. Set `COSIGN_PASSWORD=""` for a non-interactive run.
      Hint 3: `cd keys && COSIGN_PASSWORD="" cosign generate-key-pair`, then `COSIGN_PASSWORD="" cosign sign-blob --key keys/cosign.key --tlog-upload=false --output-signature release/app-1.0.tar.gz.sig release/app-1.0.tar.gz`. Check it with `cosign verify-blob --key keys/cosign.pub --signature release/app-1.0.tar.gz.sig --insecure-ignore-tlog release/app-1.0.tar.gz`.
    explanation_context: |
      A signature proves two things: the artifact has not changed since it was signed, and it was signed by the holder of the private key. Consumers verify with the public key they already trust, so a tampered download or a swapped file fails. The private key is the crown jewel: it stays out of the release and out of git, readable by its owner only. In production, cosign usually signs with short-lived certificates tied to a CI identity (keyless signing) and records the event in a public transparency log; the flags used here (`--tlog-upload=false`, `--insecure-ignore-tlog`) are only for an isolated lab.
    solution_script: |
      D=/home/labuser/work/day-91
      cd "$D/keys" && rm -f cosign.key cosign.pub
      COSIGN_PASSWORD="" cosign generate-key-pair >/dev/null 2>&1
      COSIGN_PASSWORD="" cosign sign-blob --key "$D/keys/cosign.key" --tlog-upload=false --output-signature "$D/release/app-1.0.tar.gz.sig" "$D/release/app-1.0.tar.gz" >/dev/null 2>&1
  - id_key: pin-digests
    title: Pin every image by digest
    points: 30
    is_stateful: true
    description: |
      A tag like `nginx:1.27` can be moved to different content tomorrow. A digest cannot. The file `digests.txt` lists the digests that were looked up on the registry for each `name:tag`.

      Rewrite every image in `deploy/Dockerfile` (the `FROM` lines) and `deploy/stack.yaml` (the `image:` lines) as `name:tag@sha256:...` with the matching digest from `digests.txt`. Keep the tag in front of the digest so humans can still read it. Use the right digest for each image.
    verification_script: |
      D=/home/labuser/work/day-91
      python3 - "$D" <<'PY'
      import sys, re
      D = sys.argv[1]
      table = {}
      for l in open(D + "/.orig/digests.txt"):
          if l.strip() and not l.startswith("#"):
              k, v = l.split(); table[k] = v
      def refs(path, pat):
          return re.findall(pat, open(path).read(), re.M)
      bad = []
      for path, pat, orig in (("/deploy/Dockerfile", r"^FROM\s+(\S+)", "/.orig/Dockerfile"), ("/deploy/stack.yaml", r"^\s*image:\s*(\S+)", "/.orig/stack.yaml")):
          try: new = refs(D + path, pat)
          except FileNotFoundError: print(path[1:] + " is missing"); sys.exit(1)
          old = refs(D + orig, pat)
          if len(new) != len(old): print("%s: the number of images changed" % path[1:]); sys.exit(1)
          for n, o in zip(new, old):
              want = "%s@%s" % (o, table[o])
              if n != want:
                  bad.append("%s: expected %s, found %s" % (path[1:], want, n))
      if bad:
          print("every image must be name:tag@sha256:digest with the digest from digests.txt (keep the tag for readers):")
          for b in bad[:4]: print(" ", b)
          sys.exit(1)
      PY
    hint_context: |
      Hint 1: The format is `reference@sha256:hex`, for example `nginx:1.27@sha256:5d4c...`. Container runtimes check the digest and ignore the tag when both are present.
      Hint 2: `digests.txt` has one `name:tag digest` pair per line. Three images are used in the two files, one of them twice.
      Hint 3: Edit by hand, or loop over the table with `sed -i "s#^\(FROM \)$ref\( \|$\)#\1$ref@$dig\2#"`; verify with `grep -rn 'image:\|^FROM' deploy`.
    explanation_context: |
      Pulling by tag trusts whoever controls the tag at pull time, which makes builds unrepeatable and lets a compromised registry account swap an image under a name you trust. Pinning by digest makes the deployed bytes exactly the reviewed bytes. Tools such as Renovate and Dependabot update pinned digests through pull requests so the pin does not go stale, and admission policies (day 89) can require digests. The digest in `digests.txt` plays the role of the output of `crane digest` or `docker buildx imagetools inspect`, which need a registry and therefore cannot run in this offline lab.
    solution_script: |
      D=/home/labuser/work/day-91
      cp "$D/.orig/Dockerfile" "$D/deploy/Dockerfile"; cp "$D/.orig/stack.yaml" "$D/deploy/stack.yaml"
      while read -r ref dig; do
        case "$ref" in ''|'#'*) continue;; esac
        sed -i -E "s#^(FROM +)${ref}( |\$)#\1${ref}@${dig}\2#; s#^( *image: +)${ref}\$#\1${ref}@${dig}#" "$D/deploy/Dockerfile" "$D/deploy/stack.yaml"
      done < "$D/digests.txt"
  - id_key: sbom-sign
    title: Generate a signed SBOM and scan it
    points: 30
    is_stateful: true
    description: |
      A software bill of materials (SBOM) lists the components inside what you ship. From `/home/labuser/work/day-91`:

      - generate a **CycloneDX** SBOM for the project `app/` with trivy and save it as `sbom.cdx.json`
      - scan that SBOM file (not the folder) with trivy for HIGH and CRITICAL vulnerabilities and write the number of findings into `sbom-findings.txt`
      - sign the SBOM with your key from the first task, writing `sbom.cdx.json.sig`

      Pass `--skip-db-update` to trivy.
    verification_script: |
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      ln -s /opt/trivy-cache/db "$T/db"
      trv() { trivy --cache-dir "$T" "$@"; }
      D=/home/labuser/work/day-91
      PUB="$D/keys/cosign.pub"; S="$D/sbom.cdx.json"
      [ -s "$S" ] || { echo "sbom.cdx.json not found"; exit 1; }
      [ -s "$S.sig" ] || { echo "sbom.cdx.json.sig not found: sign the SBOM"; exit 1; }
      cosign verify-blob --key "$PUB" --signature "$S.sig" --insecure-ignore-tlog "$S" >/dev/null 2>&1 || { echo "the SBOM signature does not verify against keys/cosign.pub (sign after you generate the SBOM, with your key)"; exit 1; }
      cd "$T"
      trv fs --scanners vuln --format cyclonedx --skip-db-update --quiet -o "$T/ref.json" "$D/app" 2>/dev/null
      trv sbom --severity HIGH,CRITICAL --skip-db-update --quiet --format json -o "$T/refsbom.json" "$S" 2>/dev/null
      python3 - "$S" "$T/ref.json" "$T/refsbom.json" "$D/sbom-findings.txt" <<'PY'
      import sys, json
      try:
          mine = json.load(open(sys.argv[1]))
      except Exception:
          print("sbom.cdx.json is not valid JSON"); sys.exit(1)
      if mine.get("bomFormat") != "CycloneDX":
          print("the SBOM must be CycloneDX (--format cyclonedx)"); sys.exit(1)
      ref = json.load(open(sys.argv[2]))
      names = lambda d: sorted((c.get("name"), c.get("version")) for c in d.get("components", []) if c.get("type") == "library")
      if names(mine) != names(ref):
          print("the SBOM does not list the libraries of app/ (%d found, %d expected): generate it from the app directory" % (len(names(mine)), len(names(ref)))); sys.exit(1)
      sc = json.load(open(sys.argv[3]))
      n = sum(len(r.get("Vulnerabilities") or []) for r in sc.get("Results") or [])
      try:
          got = int(open(sys.argv[4]).read().strip())
      except Exception:
          print("write the number of HIGH and CRITICAL findings from scanning the SBOM into sbom-findings.txt"); sys.exit(1)
      if got != n:
          print("sbom-findings.txt says %d, scanning the SBOM with trivy sbom shows %d HIGH/CRITICAL" % (got, n)); sys.exit(1)
      PY
    hint_context: |
      Hint 1: `trivy fs --format cyclonedx -o FILE DIR` writes the SBOM; `trivy sbom FILE` scans one.
      Hint 2: `trivy sbom --severity HIGH,CRITICAL --format json FILE` prints a report; count the entries under `Results[].Vulnerabilities`. Sign with `cosign sign-blob` as in the first task.
      Hint 3: Generate first, then sign: any change to the SBOM after signing breaks the signature. `jq '[.Results[].Vulnerabilities[]?] | length'` counts findings.
    explanation_context: |
      An SBOM turns "what is in this release?" into a file. When a new vulnerability is announced you can search stored SBOMs instead of rebuilding and rescanning every image, and customers can ask for them. Signing the SBOM binds it to your identity: a verified signature says this inventory came from you and was not edited afterwards. The same chain applies to container images in a registry: `cosign sign` stores the signature next to the image, and a cluster policy verifies it before running the image.
    solution_script: |
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      ln -s /opt/trivy-cache/db "$T/db"
      trv() { trivy --cache-dir "$T" "$@"; }
      D=/home/labuser/work/day-91
      cd "$D"
      [ -f keys/cosign.key ] || { cd keys; COSIGN_PASSWORD="" cosign generate-key-pair >/dev/null 2>&1; cd "$D"; }
      trv fs --scanners vuln --format cyclonedx --skip-db-update --quiet -o "$D/sbom.cdx.json" "$D/app" 2>/dev/null
      n=$(trv sbom --severity HIGH,CRITICAL --skip-db-update --quiet --format json "$D/sbom.cdx.json" 2>/dev/null | python3 -c "import sys,json;print(sum(len(r.get('Vulnerabilities') or []) for r in json.load(sys.stdin).get('Results') or []))")
      echo "$n" > "$D/sbom-findings.txt"
      COSIGN_PASSWORD="" cosign sign-blob --key "$D/keys/cosign.key" --tlog-upload=false --output-signature "$D/sbom.cdx.json.sig" "$D/sbom.cdx.json" >/dev/null 2>&1
---

Most attacks on software today do not break your code; they arrive through something you trust: a dependency, a base image, a build step, a download. The **supply chain** is everything between the source and what runs in production. Three habits cover a large part of the risk: sign what you build so consumers can verify it, pin what you consume so it cannot change under you, and keep an inventory so you can answer "are we affected?" quickly.

## Signing and verifying

A digital signature is made with a private key and checked with the matching public key. `cosign` signs files ("blobs") and container images. Verifying is cheap and should be automatic: in CI before deploying, in a cluster admission policy before running an image.

```bash
COSIGN_PASSWORD="" cosign generate-key-pair
COSIGN_PASSWORD="" cosign sign-blob --key cosign.key --tlog-upload=false \
   --output-signature app.sig app.tar.gz
cosign verify-blob --key cosign.pub --signature app.sig --insecure-ignore-tlog app.tar.gz
```

Change one byte of the file and verification fails. Keep `cosign.key` private (mode 600, never in git or next to the release); distribute `cosign.pub` and publish its fingerprint somewhere independent of the download.

[[lab-task:1]]

## Pin what you consume

Tags are labels that the owner can move. Digests identify content. Use `name:tag@sha256:digest` in Dockerfiles and manifests; keep the tag for readers and let an update bot propose new digests. Pin base images in particular, because every build inherits whatever they contain.

[[lab-task:2]]

## An inventory you can search

An SBOM (SPDX and CycloneDX are the two common formats) lists packages, versions and licences. Generate it at build time from the exact thing you ship, store it with the release, sign it, and scan it again when the vulnerability database changes. Scanning an SBOM does not need the source or the image any more, only the file.

```bash
trivy fs --format cyclonedx -o sbom.cdx.json app
trivy sbom --severity HIGH,CRITICAL sbom.cdx.json
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d91-q1", "type": "mcq",
    "prompt": "An attacker replaces the release file on your download server. Customers who verify the cosign signature with your public key (obtained earlier from another source) see what?",
    "options": [
      {"id": "a", "text": "Verification fails, because the new bytes do not match the signature and the attacker does not have the private key"},
      {"id": "b", "text": "Verification still passes, the file name is the same"},
      {"id": "c", "text": "Verification passes if the file size is unchanged"},
      {"id": "d", "text": "Nothing: signatures only protect the private key"}
    ],
    "correct": "a",
    "explanation": "The signature is over the exact content. Without the private key, the attacker cannot produce a valid one for different bytes. The public key must have reached the customer through a path the attacker does not control." },
  { "id": "d91-q2", "type": "mcq",
    "prompt": "Why is FROM python:3.12-slim@sha256:... safer than FROM python:3.12-slim?",
    "options": [
      {"id": "a", "text": "The digest names exact content, so a moved or compromised tag cannot change what your build pulls"},
      {"id": "b", "text": "It makes the image smaller"},
      {"id": "c", "text": "It skips vulnerability scanning"},
      {"id": "d", "text": "It removes the need for a registry"}
    ],
    "correct": "a",
    "explanation": "A tag is a mutable pointer. A digest is a hash of the content: if the bytes differ, the digest differs and the pull is refused." }
] }
```
