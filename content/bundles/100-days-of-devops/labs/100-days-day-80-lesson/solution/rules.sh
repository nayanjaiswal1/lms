export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=lb-vpc --query 'Vpcs[0].VpcId' --output text)
SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=lb-sg --query 'SecurityGroups[0].GroupId' --output text)
sub() { aws ec2 describe-subnets --filters Name=vpc-id,Values=$V Name=tag:Name,Values=$1 --query 'Subnets[0].SubnetId' --output text; }
lbarn() { aws elbv2 describe-load-balancers --query "LoadBalancers[?LoadBalancerName=='web-alb'].LoadBalancerArn|[0]" --output text; }
tgarn() { aws elbv2 describe-target-groups --query "TargetGroups[?TargetGroupName=='$1'].TargetGroupArn|[0]" --output text; }
L=$(lbarn)
LS=$(aws elbv2 describe-listeners --load-balancer-arn $L --query 'Listeners[?Port==`80`].ListenerArn|[0]' --output text)
for r in $(aws elbv2 describe-rules --listener-arn $LS --query 'Rules[?IsDefault==`false`].RuleArn' --output text); do aws elbv2 delete-rule --rule-arn $r; done
A=$(tgarn api-tg); [ "$A" != None ] && aws elbv2 delete-target-group --target-group-arn $A
A=$(aws elbv2 create-target-group --name api-tg --protocol HTTP --port 9090 --vpc-id $V --health-check-path /healthz --query 'TargetGroups[0].TargetGroupArn' --output text)
aws elbv2 create-rule --listener-arn $LS --priority 10 --conditions Field=path-pattern,Values='/api/*' --actions Type=forward,TargetGroupArn=$A >/dev/null
aws elbv2 create-rule --listener-arn $LS --priority 5 --conditions Field=path-pattern,Values='/admin/*' \
  --actions '[{"Type":"fixed-response","FixedResponseConfig":{"StatusCode":"403","ContentType":"text/plain","MessageBody":"denied"}}]' >/dev/null