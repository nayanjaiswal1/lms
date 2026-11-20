export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
for a in $(aws ec2 describe-images --owners self --filters Name=name,Values=web-1-golden --query 'Images[].ImageId' --output text); do aws ec2 deregister-image --image-id $a; done
I=$(aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 Name=instance-state-name,Values=stopped,running --query 'Reservations[].Instances[].InstanceId' --output text)
A=$(aws ec2 create-image --instance-id $I --name web-1-golden --query ImageId --output text)
aws ec2 create-tags --resources $A --tags Key=SourceInstance,Value=$I