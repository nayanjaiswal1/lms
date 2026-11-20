cd /home/labuser/work/day-59/stack
mkdir -p modules/note
cat > modules/note/variables.tf <<'EOF'
variable "name" {
  type = string
}

variable "title" {
  type = string
}

variable "body" {
  type = string
}
EOF
cat > modules/note/main.tf <<'EOF'
resource "local_file" "note" {
  filename = "${path.root}/notes/${var.name}.txt"
  content  = "# ${var.title}\n${var.body}\n"
}
EOF
cat > modules/note/outputs.tf <<'EOF'
output "path" {
  value = local_file.note.filename
}
EOF
cat > main.tf <<'EOF'
module "welcome" {
  source = "./modules/note"
  name   = "welcome"
  title  = "Welcome"
  body   = "Hello team"
}
EOF
terraform init -input=false -no-color >/dev/null
terraform apply -auto-approve -input=false -no-color >/dev/null
