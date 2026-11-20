cd /home/labuser/work/day-62/drift
cat > main.tf <<'EOF'
resource "local_file" "config" {
  filename = "${path.module}/live/app.conf"
  content  = "mode=prod\nworkers=2\n"
}
EOF
terraform apply -auto-approve -input=false -no-color >/dev/null
