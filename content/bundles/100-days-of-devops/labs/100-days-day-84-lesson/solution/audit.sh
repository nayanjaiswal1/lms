export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
OUT=/home/labuser/work/day-84/untagged.txt
: > $OUT
aws ec2 describe-instances --output json | jq -r '.Reservations[].Instances[]
  | select(((.Tags // []) | map(select(.Value != "") | .Key) | (contains(["Team"]) and contains(["CostCenter"]))) | not) | .InstanceId' >> $OUT
for b in $(aws s3api list-buckets --query 'Buckets[].Name' --output text); do
  aws s3api get-bucket-tagging --bucket $b --output json 2>/dev/null | jq -e '.TagSet | map(select(.Value != "") | .Key) | (contains(["Team"]) and contains(["CostCenter"]))' >/dev/null || echo $b >> $OUT
done
