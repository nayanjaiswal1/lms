cd /home/labuser/work/day-57/app
cat > secrets.tf <<'EOF'
resource "random_password" "admin" {
  length  = 16
  special = false
}
EOF
cat > outputs.tf <<'EOF'
output "app_url" {
  value = "http://localhost:${var.port}"
}

output "config_file" {
  value = local_file.conf.filename
}

output "admin_password" {
  value     = random_password.admin.result
  sensitive = true
}
EOF
terraform init -input=false -no-color >/dev/null
terraform apply -auto-approve -input=false -no-color >/dev/null