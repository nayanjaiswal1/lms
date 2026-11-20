cd /home/labuser/work/day-60/envs
if terraform workspace list | tr -d '* ' | grep -qx staging; then
  terraform workspace select staging >/dev/null
  terraform destroy -auto-approve -input=false -no-color -var banner=x >/dev/null
fi
terraform workspace select default >/dev/null
terraform workspace delete staging >/dev/null 2>&1 || true