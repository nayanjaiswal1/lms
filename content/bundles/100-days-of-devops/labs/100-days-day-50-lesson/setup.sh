#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-50
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  T="lab_$(head -c 16 /dev/urandom | od -An -tx1 | tr -d ' \n')"
  printf '%s' "$T" > "$D/.orig/token"
  printf '%s\n' "$T" > "$D/token.txt"
  ci-repo secrets-lab "$D/secrets-lab" >/dev/null
  cd "$D/secrets-lab"
  H=$(printf '%s' "$T" | sha256sum | cut -d' ' -f1)
  cat > call-api.sh <<EOF
#!/bin/bash
# Pretends to call an API: succeeds only for the right token (compares a SHA-256).
[ -n "\${API_TOKEN:-}" ] || { echo "API_TOKEN is not set" >&2; exit 2; }
want=$H
got=\$(printf '%s' "\$API_TOKEN" | sha256sum | cut -d' ' -f1)
if [ "\$got" = "\$want" ]; then echo "token ok (\${#API_TOKEN} characters)"; else echo "token rejected" >&2; exit 1; fi
EOF
  chmod +x call-api.sh
  mkdir -p .gitea/workflows
  cat > .gitea/workflows/leaky.yml <<'EOF'
name: leaky
on: workflow_dispatch
jobs:
  leak:
    runs-on: ubuntu-latest
    steps:
      - name: encode
        env:
          API_TOKEN: ${{ secrets.API_TOKEN }}
        run: |
          ENC=$(printf '%s' "$API_TOKEN" | base64 -w0)
          echo "encoded token: $ENC"
          echo "encoded length ${#ENC}"
EOF
  printf '# secrets-lab\n' > README.md
  git add -A && git commit -qm "initial: api caller and a leaky workflow" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  cat > "$D/README.txt" <<'EOF'
Repository: secrets-lab/. The value to store as the secret API_TOKEN is in token.txt (it is a stand-in for a real credential).
Secrets API:   PUT  /api/v1/repos/student/secrets-lab/actions/secrets/NAME    {"data":"value"}
Variables API: POST /api/v1/repos/student/secrets-lab/actions/variables/NAME  {"value":"value"}
(use ci-curl -H 'Content-Type: application/json' http://127.0.0.1:3300...)
EOF
  touch "$D/.seeded"
fi
