cd /home/labuser/work/day-61/app
rm -rf .terraform states terraform.tfstate terraform.tfstate.backup out
cat > main.tf <<'EOF'
terraform {
  backend "local" {}
}

resource "local_file" "motd" {
  filename = "${path.module}/out/motd.txt"
  content  = "state lives in a backend\n"
}
EOF
echo 'path = "states/dev.tfstate"' > dev.backend.hcl
terraform init -input=false -no-color -backend-config=dev.backend.hcl >/dev/null
terraform apply -auto-approve -input=false -no-color >/dev/null
