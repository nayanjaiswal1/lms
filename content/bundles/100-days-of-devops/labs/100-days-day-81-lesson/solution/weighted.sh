Z=$(aws route53 list-hosted-zones-by-name --dns-name mf-demo.test --query 'HostedZones[0].Id' --output text)
purge() {
  aws route53 list-resource-record-sets --hosted-zone-id $Z --output json | jq -c --arg n "$1." --arg t "$2" '.ResourceRecordSets[] | select(.Name == $n and .Type == $t)' |
  while read -r rr; do aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "{\"Changes\":[{\"Action\":\"DELETE\",\"ResourceRecordSet\":$rr}]}" >/dev/null; done
}
put() { aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "$1" >/dev/null; }
purge api.mf-demo.test A
put '{"Changes":[
  {"Action":"UPSERT","ResourceRecordSet":{"Name":"api.mf-demo.test","Type":"A","SetIdentifier":"stable","Weight":90,"TTL":60,"ResourceRecords":[{"Value":"203.0.113.30"}]}},
  {"Action":"UPSERT","ResourceRecordSet":{"Name":"api.mf-demo.test","Type":"A","SetIdentifier":"canary","Weight":10,"TTL":60,"ResourceRecords":[{"Value":"203.0.113.31"}]}}
]}'
