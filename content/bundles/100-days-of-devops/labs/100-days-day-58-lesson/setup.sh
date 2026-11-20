#!/bin/bash
set -euo pipefail
W=/home/labuser/work/day-58
D=$W/infra
mkdir -p "$D" "$W/.orig"
cd "$D"
if [ ! -e "$W/.orig/.seeded" ]; then
  cat > main.tf <<'EOF'
resource "random_pet" "server" {
  length = 2
}

resource "local_file" "cfg" {
  filename = "${path.module}/server.cfg"
  content  = "name=${random_pet.server.id}\n"
}

resource "local_file" "scratch" {
  filename = "${path.module}/scratch.txt"
  content  = "temporary\n"
}
EOF
  terraform init -input=false -no-color >/dev/null
  terraform apply -auto-approve -input=false -no-color >/dev/null
  stat -c %i server.cfg > "$W/.orig/cfg.inode"
  stat -c %i scratch.txt > "$W/.orig/scratch.inode"
  touch "$W/.orig/.seeded"
fi
