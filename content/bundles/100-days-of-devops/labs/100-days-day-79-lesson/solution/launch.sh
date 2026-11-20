export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-79
printf '#!/bin/bash\necho web-1 > /etc/hostname\n' > user-data.sh
for i in $(aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 --query 'Reservations[].Instances[].InstanceId' --output text); do aws ec2 terminate-instances --instance-ids $i >/dev/null; done
AMI=$(aws ec2 describe-images --filters 'Name=name,Values=ubuntu/images/*' --query 'sort_by(Images,&Name)[-1].ImageId' --output text)
S=$(aws ec2 describe-subnets --filters Name=tag:Name,Values=platform-subnet --query 'Subnets[0].SubnetId' --output text)
SG=$(aws ec2 describe-security-groups --filters Name=group-name,Values=platform-sg --query 'SecurityGroups[0].GroupId' --output text)
aws ec2 run-instances --image-id $AMI --instance-type t3.micro --subnet-id $S --security-group-ids $SG --user-data file://user-data.sh \
  --tag-specifications 'ResourceType=instance,Tags=[{Key=Name,Value=web-1},{Key=Env,Value=dev}]' >/dev/null
