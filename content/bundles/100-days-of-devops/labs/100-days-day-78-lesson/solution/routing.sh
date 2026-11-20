export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
V=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=mf-vpc --query 'Vpcs[0].VpcId' --output text)
sid() { aws ec2 describe-subnets --filters Name=vpc-id,Values=$V Name=tag:Name,Values=$1 --query 'Subnets[0].SubnetId' --output text; }
M=$(aws ec2 describe-route-tables --filters Name=vpc-id,Values=$V Name=association.main,Values=true --query 'RouteTables[0].RouteTableId' --output text)
aws ec2 delete-route --route-table-id $M --destination-cidr-block 0.0.0.0/0 >/dev/null 2>&1 || true
for g in $(aws ec2 describe-internet-gateways --filters Name=attachment.vpc-id,Values=$V --query 'InternetGateways[].InternetGatewayId' --output text); do aws ec2 detach-internet-gateway --internet-gateway-id $g --vpc-id $V; done
for r in $(aws ec2 describe-route-tables --filters Name=vpc-id,Values=$V --query 'RouteTables[?Associations[0].Main!=`true`].RouteTableId' --output text); do
  for a in $(aws ec2 describe-route-tables --route-table-ids $r --query 'RouteTables[].Associations[].RouteTableAssociationId' --output text); do aws ec2 disassociate-route-table --association-id $a; done
  aws ec2 delete-route-table --route-table-id $r; done
for g in $(aws ec2 describe-internet-gateways --filters Name=tag:Name,Values=mf-igw --query 'InternetGateways[].InternetGatewayId' --output text); do aws ec2 delete-internet-gateway --internet-gateway-id $g; done
IGW=$(aws ec2 create-internet-gateway --tag-specifications 'ResourceType=internet-gateway,Tags=[{Key=Name,Value=mf-igw}]' --query InternetGateway.InternetGatewayId --output text)
aws ec2 attach-internet-gateway --internet-gateway-id $IGW --vpc-id $V
RT=$(aws ec2 create-route-table --vpc-id $V --tag-specifications 'ResourceType=route-table,Tags=[{Key=Name,Value=public-rt}]' --query RouteTable.RouteTableId --output text)
aws ec2 create-route --route-table-id $RT --destination-cidr-block 0.0.0.0/0 --gateway-id $IGW >/dev/null
aws ec2 associate-route-table --route-table-id $RT --subnet-id $(sid public-a) >/dev/null
aws ec2 associate-route-table --route-table-id $RT --subnet-id $(sid public-b) >/dev/null
