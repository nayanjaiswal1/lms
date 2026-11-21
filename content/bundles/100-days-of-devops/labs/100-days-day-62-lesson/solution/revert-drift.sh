#!/bin/bash
cd /home/labuser/work/day-62/drift
cat > main.tf <<'EOF'
resource "local_file" "config" {
  filename = "${path.module}/live/app.conf"
  content  = "mode=prod\nworkers=2\n"
}
EOF
terraform apply -auto-approve -input=false -no-color >/dev/null
sed -i 's/workers=2/workers=5/' live/app.conf
terraform plan -input=false -no-color -out=drift.tfplan >/dev/null || true
terraform apply -auto-approve -input=false -no-color >/dev/null
