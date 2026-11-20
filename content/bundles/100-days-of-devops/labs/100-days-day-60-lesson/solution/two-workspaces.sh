cd /home/labuser/work/day-60/envs
for ws in dev staging; do
  terraform workspace select "$ws" >/dev/null 2>&1 || terraform workspace new "$ws" >/dev/null
  terraform apply -auto-approve -input=false -no-color >/dev/null
done
