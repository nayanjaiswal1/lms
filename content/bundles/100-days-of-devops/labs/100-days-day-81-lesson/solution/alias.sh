Z=$(aws route53 list-hosted-zones-by-name --dns-name mf-demo.test --query 'HostedZones[0].Id' --output text)
purge() {
  aws route53 list-resource-record-sets --hosted-zone-id $Z --output json | jq -c --arg n "$1." --arg t "$2" '.ResourceRecordSets[] | select(.Name == $n and .Type == $t)' |
  while read -r rr; do aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "{\"Changes\":[{\"Action\":\"DELETE\",\"ResourceRecordSet\":$rr}]}" >/dev/null; done
}
put() { aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "$1" >/dev/null; }
read -r DNS HZ < <(aws elbv2 describe-load-balancers --names edge-alb --query 'LoadBalancers[0].[DNSName,CanonicalHostedZoneId]' --output text)
purge mf-demo.test A
put "{\"Changes\":[{\"Action\":\"UPSERT\",\"ResourceRecordSet\":{\"Name\":\"mf-demo.test\",\"Type\":\"A\",\"AliasTarget\":{\"HostedZoneId\":\"$HZ\",\"DNSName\":\"$DNS\",\"EvaluateTargetHealth\":true}}}]}"
