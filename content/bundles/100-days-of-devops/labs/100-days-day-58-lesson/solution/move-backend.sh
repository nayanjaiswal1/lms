cd /home/labuser/work/day-58/infra
mkdir -p state
cat > backend.tf <<'EOF'
terraform {
  backend "local" {
    path = "state/infra.tfstate"
  }
}
EOF
terraform init -migrate-state -force-copy -input=false -no-color >/dev/null