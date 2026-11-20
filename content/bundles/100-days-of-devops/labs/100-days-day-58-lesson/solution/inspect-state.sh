cd /home/labuser/work/day-58/infra
terraform state list > resources.txt
terraform state show -no-color random_pet.server | awk '$1=="id"{gsub(/"/,"",$3); print $3}' > pet-name.txt
