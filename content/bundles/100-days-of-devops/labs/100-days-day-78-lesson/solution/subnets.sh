export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
for v in $(aws ec2 describe-vpcs --filters Name=tag:Name,Values=mf-vpc --query 'Vpcs[].VpcId' --output text); do
  for s in $(aws ec2 describe-subnets --filters Name=vpc-id,Values=$v --query 'Subnets[].SubnetId' --output text); do aws ec2 delete-subnet --subnet-id $s; done
  for g in $(aws ec2 describe-internet-gateways --filters Name=attachment.vpc-id,Values=$v --query 'InternetGateways[].InternetGatewayId' --output text); do aws ec2 detach-internet-gateway --internet-gateway-id $g --vpc-id $v; aws ec2 delete-internet-gateway --internet-gateway-id $g; done
  for r in $(aws ec2 describe-route-tables --filters Name=vpc-id,Values=$v --query 'RouteTables[?Associations[0].Main!=`true`].RouteTableId' --output text); do
    for a in $(aws ec2 describe-route-tables --route-table-ids $r --query 'RouteTables[].Associations[].RouteTableAssociationId' --output text); do aws ec2 disassociate-route-table --association-id $a; done
    aws ec2 delete-route-table --route-table-id $r; done
  for sg in $(aws ec2 describe-security-groups --filters Name=vpc-id,Values=$v --query 'SecurityGroups[?GroupName!=`default`].GroupId' --output text); do aws ec2 delete-security-group --group-id $sg; done
  aws ec2 delete-vpc --vpc-id $v
done
V=$(aws ec2 create-vpc --cidr-block 10.20.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=mf-vpc}]' --query Vpc.VpcId --output text)
mk() { aws ec2 create-subnet --vpc-id $V --cidr-block $2 --availability-zone $3 --tag-specifications "ResourceType=subnet,Tags=[{Key=Name,Value=$1}]" --query Subnet.SubnetId --output text; }
for s in $(mk public-a 10.20.0.0/24 us-east-1a) $(mk public-b 10.20.1.0/24 us-east-1b); do aws ec2 modify-subnet-attribute --subnet-id $s --map-public-ip-on-launch; done
mk private-a 10.20.10.0/24 us-east-1a >/dev/null
mk private-b 10.20.11.0/24 us-east-1b >/dev/null
