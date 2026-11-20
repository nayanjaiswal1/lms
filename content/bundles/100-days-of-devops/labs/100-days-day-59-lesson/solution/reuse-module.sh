cd /home/labuser/work/day-59/stack
cat > main.tf <<'EOF'
module "welcome" {
  source = "./modules/note"
  name   = "welcome"
  title  = "Welcome"
  body   = "Hello team"
}

module "goodbye" {
  source = "./modules/note"
  name   = "goodbye"
  title  = "Goodbye"
  body   = "See you soon"
}
EOF
cat > outputs.tf <<'EOF'
output "note_paths" {
  value = {
    welcome = module.welcome.path
    goodbye = module.goodbye.path
  }
}
EOF
terraform init -input=false -no-color >/dev/null
terraform apply -auto-approve -input=false -no-color >/dev/null
