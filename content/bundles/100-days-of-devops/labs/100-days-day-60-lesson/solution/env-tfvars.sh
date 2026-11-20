cd /home/labuser/work/day-60/envs
mkdir -p envs
printf 'banner = "DEV"\n' > envs/dev.tfvars
printf 'banner = "PROD"\n' > envs/prod.tfvars
grep -q 'variable "banner"' main.tf || cat >> main.tf <<'EOF'

variable "banner" {
  type = string
}

resource "local_file" "banner" {
  filename = "${path.module}/out/banner-${terraform.workspace}.txt"
  content  = "banner=${var.banner}\n"
}
EOF
for ws in dev prod; do
  terraform workspace select "$ws" >/dev/null
  terraform apply -auto-approve -input=false -no-color -var-file="envs/$ws.tfvars" >/dev/null
done
