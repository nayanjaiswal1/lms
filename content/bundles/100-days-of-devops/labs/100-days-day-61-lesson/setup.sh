#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-61
mkdir -p "$D/app" "$D/lockdemo"
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/app/main.tf" <<'EOF'
terraform {
  backend "local" {}
}

resource "local_file" "motd" {
  filename = "${path.module}/out/motd.txt"
  content  = "state lives in a backend\n"
}
EOF
  cat > "$D/lockdemo/main.tf" <<'EOF'
terraform {
  backend "local" {
    path = "states/lock.tfstate"
  }
}

variable "hold" {
  type    = number
  default = 0
}

resource "null_resource" "slow" {
  provisioner "local-exec" {
    command = "sleep ${var.hold}"
  }
}
EOF
  cat > "$D/hold.sh" <<'EOF'
#!/bin/bash
# Replaces the slow resource; the apply holds the state lock for about 8 seconds.
cd /home/labuser/work/day-61/lockdemo
exec terraform apply -auto-approve -input=false -no-color -var hold=8 -replace=null_resource.slow
EOF
  chmod +x "$D/hold.sh"
  (cd "$D/lockdemo" && terraform init -input=false -no-color >/dev/null && terraform apply -auto-approve -input=false -no-color >/dev/null)
  touch "$D/.seeded"
fi
