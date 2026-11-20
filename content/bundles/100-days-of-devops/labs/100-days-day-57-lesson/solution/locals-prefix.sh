cd /home/labuser/work/day-57/app
grep -q app_name variables.tf || cat >> variables.tf <<'EOF'

variable "app_name" {
  type    = string
  default = "shop"
}
EOF
cat > main.tf <<'EOF'
locals {
  name_prefix = "${var.app_name}-${var.env}"
}

resource "local_file" "conf" {
  filename = "${path.module}/${local.name_prefix}.conf"
  content  = "env=${var.env}\nport=${var.port}\n"
}
EOF
terraform apply -auto-approve -input=false -no-color >/dev/null
