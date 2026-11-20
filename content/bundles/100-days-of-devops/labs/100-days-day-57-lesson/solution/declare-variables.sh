cd /home/labuser/work/day-57/app
cat > variables.tf <<'EOF'
variable "env" {
  type    = string
  default = "dev"
}

variable "port" {
  type    = number
  default = 8080

  validation {
    condition     = var.port >= 1024 && var.port <= 65535
    error_message = "port must be between 1024 and 65535."
  }
}
EOF
cat > main.tf <<'EOF'
resource "local_file" "conf" {
  filename = "${path.module}/app.conf"
  content  = "env=${var.env}\nport=${var.port}\n"
}
EOF
rm -f terraform.tfvars
terraform apply -auto-approve -input=false -no-color >/dev/null
