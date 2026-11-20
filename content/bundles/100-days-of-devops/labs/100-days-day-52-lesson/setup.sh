#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-52
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo secure-pipe "$D/secure-pipe" >/dev/null
  cd "$D/secure-pipe"
  mkdir -p scripts .gitea/workflows
  cat > build.sh <<'EOF'
#!/bin/bash
echo "building..."
echo "workspace files:"
ls -1
EOF
  chmod +x build.sh
  cat > scripts/check-token.sh <<'EOF'
#!/bin/bash
# Tries to create a release with the workflow token. A least-privilege token must be refused.
# Needs T (token) and API (repository API address) in the environment.
code=$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: token ${T:?T is not set}" -H 'Content-Type: application/json' \
  -X POST "${API:?API is not set}/releases" -d '{"tag_name":"probe-token","name":"probe"}')
if [ "$code" = 403 ] || [ "$code" = 401 ]; then echo "write blocked ($code)"; else echo "WRITE ALLOWED ($code)"; exit 1; fi
EOF
  chmod +x scripts/check-token.sh
  cat > .gitea/workflows/build.yml <<'EOF'
name: build
on: [push]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@main
      - name: show commit
        run: |
          echo "commit message: ${{ github.event.head_commit.message }}"
      - name: build
        run: ./build.sh
EOF
  printf '# secure-pipe\n' > README.md
  git add -A && git commit -qm "initial: a working but careless pipeline" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  echo "Repository: secure-pipe/. The only workflow is .gitea/workflows/build.yml. Find the commit of an action tag with: git ls-remote http://127.0.0.1:3300/actions/checkout.git refs/tags/v4" > "$D/README.txt"
  touch "$D/.seeded"
fi
