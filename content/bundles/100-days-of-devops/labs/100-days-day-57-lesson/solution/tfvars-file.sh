cd /home/labuser/work/day-57/app
printf 'env  = "staging"\nport = 9090\n' > terraform.tfvars
terraform apply -auto-approve -input=false -no-color >/dev/null
