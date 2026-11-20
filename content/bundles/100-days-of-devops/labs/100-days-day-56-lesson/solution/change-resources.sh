cd /home/labuser/work/day-56/site
cat > main.tf <<'EOF'
resource "local_file" "motd" {
  filename = "${path.module}/motd.txt"
  content  = "Hello again\n"
}

resource "null_resource" "stamp" {
  triggers = { version = "1" }
}
EOF
terraform init -input=false -no-color >/dev/null
terraform apply -auto-approve -input=false -no-color >/dev/null
