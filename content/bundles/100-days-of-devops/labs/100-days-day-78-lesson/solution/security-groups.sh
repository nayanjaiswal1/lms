export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=mf-vpc --query 'Vpcs[0].VpcId' --output text)
for n in db-sg web-sg; do
  g=$(aws ec2 describe-security-groups --filters Name=vpc-id,Values=$V Name=group-name,Values=$n --query 'SecurityGroups[0].GroupId' --output text)
  [ "$g" != None ] && aws ec2 delete-security-group --group-id $g
done
W=$(aws ec2 create-security-group --group-name web-sg --description web --vpc-id $V --query GroupId --output text)
D=$(aws ec2 create-security-group --group-name db-sg --description db --vpc-id $V --query GroupId --output text)
aws ec2 authorize-security-group-ingress --group-id $W --protocol tcp --port 80 --cidr 0.0.0.0/0 >/dev/null
aws ec2 authorize-security-group-ingress --group-id $W --protocol tcp --port 443 --cidr 0.0.0.0/0 >/dev/null
aws ec2 authorize-security-group-ingress --group-id $W --protocol tcp --port 22 --cidr 10.20.0.0/16 >/dev/null
aws ec2 authorize-security-group-ingress --group-id $D --protocol tcp --port 5432 --source-group $W >/dev/null