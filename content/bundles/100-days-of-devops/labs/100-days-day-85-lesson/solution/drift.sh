export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-85
bash "$D/hand-edit.sh" >/dev/null
cd "$D/stack"
terraform apply -auto-approve -input=false -no-color >/dev/null
