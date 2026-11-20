cd /home/labuser/work/day-56/site
terraform plan -out=tfplan -input=false -no-color >/dev/null
terraform apply -input=false -no-color tfplan >/dev/null
