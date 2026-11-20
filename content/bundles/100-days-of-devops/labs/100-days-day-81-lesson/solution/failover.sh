Z=$(aws route53 list-hosted-zones-by-name --dns-name mf-demo.test --query 'HostedZones[0].Id' --output text)
purge() {
  aws route53 list-resource-record-sets --hosted-zone-id $Z --output json | jq -c --arg n "$1." --arg t "$2" '.ResourceRecordSets[] | select(.Name == $n and .Type == $t)' |
  while read -r rr; do aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "{\"Changes\":[{\"Action\":\"DELETE\",\"ResourceRecordSet\":$rr}]}" >/dev/null; done
}
put() { aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "$1" >/dev/null; }
for h in $(aws route53 list-health-checks --query 'HealthChecks[].Id' --output text); do
  aws route53 delete-health-check --health-check-id $h >/dev/null 2>&1 || true
done
purge shop.mf-demo.test A
H=$(aws route53 create-health-check --caller-reference "shop-$(date +%s%N)" \
  --health-check-config '{"Type":"HTTP","IPAddress":"203.0.113.40","Port":80,"ResourcePath":"/healthz"}' --query HealthCheck.Id --output text)
put "{\"Changes\":[
  {\"Action\":\"UPSERT\",\"ResourceRecordSet\":{\"Name\":\"shop.mf-demo.test\",\"Type\":\"A\",\"SetIdentifier\":\"primary\",\"Failover\":\"PRIMARY\",\"HealthCheckId\":\"$H\",\"TTL\":60,\"ResourceRecords\":[{\"Value\":\"203.0.113.40\"}]}},
  {\"Action\":\"UPSERT\",\"ResourceRecordSet\":{\"Name\":\"shop.mf-demo.test\",\"Type\":\"A\",\"SetIdentifier\":\"secondary\",\"Failover\":\"SECONDARY\",\"TTL\":60,\"ResourceRecords\":[{\"Value\":\"203.0.113.41\"}]}}
]}"