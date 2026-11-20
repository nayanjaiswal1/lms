cd /home/labuser/work/day-59/stack
cat > main.tf <<'EOF'
locals {
  notes = {
    welcome = { title = "Welcome", body = "Hello team" }
    goodbye = { title = "Goodbye", body = "See you soon" }
    faq     = { title = "FAQ", body = "Ask in the channel" }
  }
}

module "note" {
  source   = "./modules/note"
  for_each = local.notes
  name     = each.key
  title    = each.value.title
  body     = each.value.body
}

moved {
  from = module.welcome
  to   = module.note["welcome"]
}

moved {
  from = module.goodbye
  to   = module.note["goodbye"]
}
EOF
cat > outputs.tf <<'EOF'
output "note_paths" {
  value = { for k, m in module.note : k => m.path }
}
EOF
terraform init -input=false -no-color >/dev/null
terraform apply -auto-approve -input=false -no-color >/dev/null