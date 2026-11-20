cd /home/labuser/work/day-61/app
echo 'path = "states/archive/app.tfstate"' > archive.backend.hcl
terraform init -input=false -no-color -migrate-state -force-copy -backend-config=archive.backend.hcl >/dev/null
