#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-60/envs
mkdir -p "$D"
cd "$D"
if [ ! -e .seeded ]; then
  cat > main.tf <<'EOF'
resource "local_file" "env" {
  filename = "${path.module}/out/env-${terraform.workspace}.txt"
  content  = "environment=${terraform.workspace}\n"
}
EOF
  terraform init -input=false -no-color >/dev/null
  touch .seeded
fi
