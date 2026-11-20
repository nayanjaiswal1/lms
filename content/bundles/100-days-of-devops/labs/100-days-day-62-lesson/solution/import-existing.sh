cd /home/labuser/work/day-62/import
rm -f terraform.tfstate terraform.tfstate.backup
cat > main.tf <<'EOF'
resource "random_integer" "ticket" {
  min = 1000
  max = 999999
}
EOF
terraform init -input=false -no-color >/dev/null
n=$(sed -n 's/^ticket=\([0-9]*\) .*/\1/p' legacy/ticket.txt)
terraform import -input=false -no-color random_integer.ticket "$n,1000,999999" >/dev/null
