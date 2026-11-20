#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-62
mkdir -p "$D/import/legacy" "$D/drift/live"
if [ ! -e "$D/.seeded" ]; then
  n=$(( (RANDOM * 32768 + RANDOM) % 900000 + 1000 ))
  printf 'ticket=%s range=1000-999999\n' "$n" > "$D/import/legacy/ticket.txt"
  printf '# Resources are added by the student.\n' > "$D/import/main.tf"
  cat > "$D/drift/main.tf" <<'EOF'
resource "local_file" "config" {
  filename = "${path.module}/live/app.conf"
  content  = "mode=prod\nworkers=2\n"
}
EOF
  (cd "$D/drift" && terraform init -input=false -no-color >/dev/null && terraform apply -auto-approve -input=false -no-color >/dev/null)
  touch "$D/.seeded"
fi
