export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=lb-vpc --query 'Vpcs[0].VpcId' --output text)
SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=lb-sg --query 'SecurityGroups[0].GroupId' --output text)
sub() { aws ec2 describe-subnets --filters Name=vpc-id,Values=$V Name=tag:Name,Values=$1 --query 'Subnets[0].SubnetId' --output text; }
lbarn() { aws elbv2 describe-load-balancers --query "LoadBalancers[?LoadBalancerName=='web-alb'].LoadBalancerArn|[0]" --output text; }
tgarn() { aws elbv2 describe-target-groups --query "TargetGroups[?TargetGroupName=='$1'].TargetGroupArn|[0]" --output text; }
L=$(lbarn); T=$(tgarn web-tg)
for x in $(aws elbv2 describe-listeners --load-balancer-arn $L --query 'Listeners[].ListenerArn' --output text); do aws elbv2 delete-listener --listener-arn $x; done
aws elbv2 create-listener --load-balancer-arn $L --protocol HTTP --port 80 --default-actions Type=forward,TargetGroupArn=$T >/dev/null
OLD=$(aws elbv2 describe-target-health --target-group-arn $T --query 'TargetHealthDescriptions[].Target.Id' --output text)
for i in $OLD; do aws elbv2 deregister-targets --target-group-arn $T --targets Id=$i; done
IDS=$(aws ec2 describe-instances --filters Name=tag:Role,Values=app Name=instance-state-name,Values=running --query 'Reservations[].Instances[].InstanceId' --output text)
aws elbv2 register-targets --target-group-arn $T --targets $(for i in $IDS; do printf 'Id=%s ' $i; done)
