export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=lb-vpc --query 'Vpcs[0].VpcId' --output text)
SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=lb-sg --query 'SecurityGroups[0].GroupId' --output text)
sub() { aws ec2 describe-subnets --filters Name=vpc-id,Values=$V Name=tag:Name,Values=$1 --query 'Subnets[0].SubnetId' --output text; }
lbarn() { aws elbv2 describe-load-balancers --query "LoadBalancers[?LoadBalancerName=='web-alb'].LoadBalancerArn|[0]" --output text; }
tgarn() { aws elbv2 describe-target-groups --query "TargetGroups[?TargetGroupName=='$1'].TargetGroupArn|[0]" --output text; }
L=$(lbarn); [ "$L" != None ] && aws elbv2 delete-load-balancer --load-balancer-arn $L
T=$(tgarn web-tg); [ "$T" != None ] && aws elbv2 delete-target-group --target-group-arn $T
aws elbv2 create-target-group --name web-tg --protocol HTTP --port 8080 --vpc-id $V --health-check-path /healthz --matcher HttpCode=200 >/dev/null
aws elbv2 create-load-balancer --name web-alb --subnets $(sub lb-a) $(sub lb-b) --security-groups $SG --scheme internet-facing --type application >/dev/null
