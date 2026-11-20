export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-84
while IFS=, read -r res team cc; do
  case "$res" in
    i-*) id=$res ;;
    mf-*) id= ;;
    *) id=$(aws ec2 describe-instances --filters Name=tag:Name,Values=$res --query 'Reservations[].Instances[].InstanceId' --output text) ;;
  esac
  if [ -n "$id" ]; then
    aws ec2 create-tags --resources $id --tags Key=Team,Value=$team Key=CostCenter,Value=$cc
    aws ec2 delete-tags --resources $id --tags Key=team 2>/dev/null || true
  else
    set_json=$(aws s3api get-bucket-tagging --bucket $res --output json 2>/dev/null || echo '{"TagSet":[]}')
    new=$(echo "$set_json" | jq -c --arg n $res --arg t $team --arg c $cc '.TagSet | map(select(.Key != "Team" and .Key != "CostCenter")) | (if any(.[]; .Key == "Name") then . else . + [{Key:"Name",Value:$n}] end) + [{Key:"Team",Value:$t},{Key:"CostCenter",Value:$c}] | {TagSet: .}')
    aws s3api put-bucket-tagging --bucket $res --tagging "$new"
  fi
done < <(tail -n +2 owners.csv)
