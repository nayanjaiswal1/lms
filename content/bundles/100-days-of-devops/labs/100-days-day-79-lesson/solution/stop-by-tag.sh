export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
IDS=$(aws ec2 describe-instances --filters Name=tag:Env,Values=dev Name=instance-state-name,Values=running --query 'Reservations[].Instances[].InstanceId' --output text)
[ -z "$IDS" ] || aws ec2 stop-instances --instance-ids $IDS >/dev/null
IDS=$(aws ec2 describe-instances --filters Name=tag:Env,Values=prod Name=instance-state-name,Values=stopped --query 'Reservations[].Instances[].InstanceId' --output text)
[ -z "$IDS" ] || aws ec2 start-instances --instance-ids $IDS >/dev/null
