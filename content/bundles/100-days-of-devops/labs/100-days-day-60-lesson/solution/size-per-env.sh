cd /home/labuser/work/day-60/envs
cat > main.tf <<'EOF'
locals {
  replicas = { dev = 1, staging = 2, prod = 3 }
}

resource "local_file" "env" {
  filename = "${path.module}/out/env-${terraform.workspace}.txt"
  content  = "environment=${terraform.workspace}\n"
}

resource "local_file" "replica" {
  count    = lookup(local.replicas, terraform.workspace, 1)
  filename = "${path.module}/out/replica-${terraform.workspace}-${count.index}.txt"
  content  = "replica ${count.index} of ${terraform.workspace}\n"
}
EOF
for ws in dev staging prod; do
  terraform workspace select "$ws" >/dev/null 2>&1 || terraform workspace new "$ws" >/dev/null
  terraform apply -auto-approve -input=false -no-color >/dev/null
done
