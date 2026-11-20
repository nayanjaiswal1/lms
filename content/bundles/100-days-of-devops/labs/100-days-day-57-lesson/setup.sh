#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-57/app
mkdir -p "$D"
cd "$D"
if [ ! -e .seeded ]; then
  cat > main.tf <<'EOF'
resource "local_file" "conf" {
  filename = "${path.module}/app.conf"
  content  = "env=dev\nport=8080\n"
}
EOF
  terraform init -input=false -no-color >/dev/null
  terraform apply -auto-approve -input=false -no-color >/dev/null
  touch .seeded
fi
