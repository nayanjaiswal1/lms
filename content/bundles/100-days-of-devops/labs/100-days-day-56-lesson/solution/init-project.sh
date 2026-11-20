D=/home/labuser/work/day-56/site
mkdir -p "$D" && cd "$D"
rm -rf .terraform .terraform.lock.hcl
cat > main.tf <<'EOF'
resource "local_file" "motd" {
  filename = "${path.module}/motd.txt"
  content  = "Hello from Terraform\n"
}
EOF
terraform init -input=false -no-color >/dev/null
