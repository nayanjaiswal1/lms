export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-84
IDLE=$(aws ec2 describe-volumes --filters Name=status,Values=available Name=tag:Seed,Values=1 --output json \
  | jq -c '[.Volumes[] | select((.Tags // []) | any(.Key == "Keep" and .Value == "true") | not) | {id: .VolumeId, size: .Size}]')
TOTAL=$(echo "$IDLE" | jq '[.[].size] | add // 0')
for id in $(echo "$IDLE" | jq -r '.[].id'); do aws ec2 delete-volume --volume-id $id; done
[ "$TOTAL" -gt 0 ] && echo $TOTAL > saved-gb.txt
for id in $(aws ec2 describe-snapshots --filters Name=tag:Seed,Values=1 --output json \
  | jq -r '.Snapshots[] | select((.Tags | any(.Key == "Keep" and .Value == "true") | not) and (.Tags | any(.Key == "ExpireOn" and .Value < "2026-01-01"))) | .SnapshotId'); do
  aws ec2 delete-snapshot --snapshot-id $id
done