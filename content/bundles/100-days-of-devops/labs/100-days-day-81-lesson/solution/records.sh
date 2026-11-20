Z=$(aws route53 list-hosted-zones-by-name --dns-name mf-demo.test --query 'HostedZones[0].Id' --output text)
purge() {
  aws route53 list-resource-record-sets --hosted-zone-id $Z --output json | jq -c --arg n "$1." --arg t "$2" '.ResourceRecordSets[] | select(.Name == $n and .Type == $t)' |
  while read -r rr; do aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "{\"Changes\":[{\"Action\":\"DELETE\",\"ResourceRecordSet\":$rr}]}" >/dev/null; done
}
put() { aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "$1" >/dev/null; }
purge www.mf-demo.test A; purge docs.mf-demo.test CNAME; purge mf-demo.test MX; purge mf-demo.test TXT; purge mf-demo.test CNAME
cat > /home/labuser/work/day-81/changes.json <<'EOF2'
{"Changes": [
  {"Action": "UPSERT", "ResourceRecordSet": {"Name": "www.mf-demo.test", "Type": "A", "TTL": 60, "ResourceRecords": [{"Value": "203.0.113.20"}]}},
  {"Action": "UPSERT", "ResourceRecordSet": {"Name": "docs.mf-demo.test", "Type": "CNAME", "TTL": 300, "ResourceRecords": [{"Value": "www.mf-demo.test"}]}},
  {"Action": "UPSERT", "ResourceRecordSet": {"Name": "mf-demo.test", "Type": "MX", "TTL": 300, "ResourceRecords": [{"Value": "10 mail.mf-demo.test"}]}},
  {"Action": "UPSERT", "ResourceRecordSet": {"Name": "mf-demo.test", "Type": "TXT", "TTL": 300, "ResourceRecords": [{"Value": "\"v=spf1 -all\""}]}}
]}
EOF2
aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch file:///home/labuser/work/day-81/changes.json >/dev/null
