---
kind: lesson
id_key: 100-days/day-81/lesson
course: 100-days-of-devops
section: day-81-dns
section_title: "Day 81: DNS"
section_position: 97
title: "Day 81: Hosted zones, record types, alias records and routing policies"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-cloud:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
    D=/home/labuser/work/day-81
    mkdir -p "$D/.orig"
    # moto keeps all state in memory; start it once per container, detached from this shell.
    if ! curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1; then
      setsid nohup moto_server -H 127.0.0.1 -p 5566 >/tmp/moto.log 2>&1 </dev/null &
      for i in $(seq 1 60); do curl -sf -m 1 $AWS_ENDPOINT_URL/moto-api/ >/dev/null 2>&1 && break; sleep 0.5; done
    fi
    # The platform team's zone (www still has the old address and a one-day TTL) and a load balancer.
    if [ "$(aws route53 list-hosted-zones --query "length(HostedZones[?Name=='mf-demo.test.'])" --output text)" = 0 ]; then
      Z=$(aws route53 create-hosted-zone --name mf-demo.test --caller-reference seed-81 --query HostedZone.Id --output text)
      aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch \
        '{"Changes":[{"Action":"CREATE","ResourceRecordSet":{"Name":"www.mf-demo.test","Type":"A","TTL":86400,"ResourceRecords":[{"Value":"203.0.113.10"}]}}]}' >/dev/null
    fi
    if [ "$(aws elbv2 describe-load-balancers --query "length(LoadBalancers[?LoadBalancerName=='edge-alb'])" --output text)" = 0 ]; then
      V=$(aws ec2 create-vpc --cidr-block 10.50.0.0/16 --query Vpc.VpcId --output text)
      A=$(aws ec2 create-subnet --vpc-id $V --cidr-block 10.50.0.0/24 --availability-zone us-east-1a --query Subnet.SubnetId --output text)
      B=$(aws ec2 create-subnet --vpc-id $V --cidr-block 10.50.1.0/24 --availability-zone us-east-1b --query Subnet.SubnetId --output text)
      aws elbv2 create-load-balancer --name edge-alb --subnets $A $B --type application >/dev/null
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF2'
    Day 81 works against moto, a local mock of the AWS API on 127.0.0.1:5566.
    The hosted zone mf-demo.test and a load balancer called edge-alb already exist.
    Nothing here touches a real account or the real DNS.
    EOF2
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: records
    title: Cut over www and publish CNAME, MX and TXT records
    points: 25
    is_stateful: true
    description: |
      The zone `mf-demo.test` already exists (`aws route53 list-hosted-zones`). Its record `www` still points at the old server with a one-day TTL. Make these changes in the zone:

      - `www` (type A): the new address `203.0.113.20` with a TTL of 60 seconds, replacing the old record (there must be exactly one `www` A record afterwards)
      - `docs` (type CNAME): an alias name for `www.mf-demo.test`
      - the apex `mf-demo.test` (type MX): one mail server, priority 10, host `mail.mf-demo.test`
      - the apex `mf-demo.test` (type TXT): the single SPF policy `"v=spf1 -all"` (Route 53 wants TXT values wrapped in double quotes)

      There must be no CNAME at the apex.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      r53 = c("route53")
      def nm(s): return s.rstrip(".").lower()
      zs = [z for z in r53.list_hosted_zones()["HostedZones"] if nm(z["Name"]) == "mf-demo.test"]
      if len(zs) != 1: fail("need exactly one hosted zone named mf-demo.test, found %d" % len(zs))
      ZID = zs[0]["Id"]
      def recs(name, typ):
          out, kw = [], {}
          while True:
              p = r53.list_resource_record_sets(HostedZoneId=ZID, **kw)
              out += p["ResourceRecordSets"]
              if not p.get("IsTruncated"): break
              kw = {"StartRecordName": p["NextRecordName"], "StartRecordType": p["NextRecordType"]}
          return [x for x in out if nm(x["Name"]) == nm(name) and x["Type"] == typ]
      def vals(x): return sorted(v["Value"] for v in x.get("ResourceRecords", []))
      def one(name, typ):
          l = recs(name, typ)
          if len(l) != 1: fail("expected exactly one %s record for %s, found %d" % (typ, name, len(l)))
          return l[0]
      w = one("www.mf-demo.test", "A")
      if "AliasTarget" in w or w.get("TTL") != 60 or vals(w) != ["203.0.113.20"]:
          fail("www must be an A record with TTL 60 and the single value 203.0.113.20")
      d = one("docs.mf-demo.test", "CNAME")
      if [nm(v) for v in vals(d)] != ["www.mf-demo.test"]: fail("docs must be a CNAME to www.mf-demo.test")
      m = one("mf-demo.test", "MX")
      if [" ".join([v.split()[0], nm(v.split()[1])]) for v in vals(m) if len(v.split()) == 2] != ["10 mail.mf-demo.test"] or len(vals(m)) != 1:
          fail("the apex MX record must hold exactly one value: priority 10 and host mail.mf-demo.test")
      t = one("mf-demo.test", "TXT")
      tv = vals(t)
      if len(tv) != 1 or not tv[0].startswith('"') or tv[0].strip('"') != "v=spf1 -all":
          fail('the apex TXT record must be the single quoted value "v=spf1 -all"')
      if recs("mf-demo.test", "CNAME"): fail("a CNAME cannot live at the zone apex: it would hide the NS, SOA, MX and TXT records")
      PY
    hint_context: |
      Hint 1: Records change through `aws route53 change-resource-record-sets --hosted-zone-id ZONE --change-batch file://changes.json`. Find the zone id with `aws route53 list-hosted-zones-by-name --dns-name mf-demo.test`. The action `UPSERT` creates a record or replaces the one with the same name and type, so use it for `www`.
      Hint 2: A change batch is `{"Changes": [{"Action": "UPSERT", "ResourceRecordSet": {"Name": "www.mf-demo.test", "Type": "A", "TTL": 60, "ResourceRecords": [{"Value": "203.0.113.20"}]}}, ...]}`. You can put all four records in one batch; the batch is applied together.
      Hint 3: An MX value holds the priority and the host in one string: `"10 mail.mf-demo.test"`. A TXT value carries its own quotes inside the JSON string: `"\"v=spf1 -all\""`. The CNAME value is the target name: `www.mf-demo.test`.
    explanation_context: |
      A hosted zone is the set of records a DNS provider answers for one domain. Each record is identified by its name and type, and carries a TTL, the number of seconds a resolver may cache the answer. `UPSERT` is the safe way to edit: it creates or replaces, so a script can run twice. The old one-day TTL is why a cutover is planned: resolvers that cached the old answer keep using it for up to a day, so teams lower the TTL ahead of a move and raise it afterwards. A CNAME says "this name is an alias for another name" and must be the only record of its name, which is why it is not allowed at the apex where NS, SOA, MX and TXT records already live. MX values carry a priority (lower is tried first), and TXT values are free text, used for SPF and ownership proofs. The check reads the zone back from the API.
    solution_script: |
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
  - id_key: alias
    title: Point the apex at the load balancer with an alias record
    points: 25
    is_stateful: true
    description: |
      The load balancer `edge-alb` already exists (`aws elbv2 describe-load-balancers`). Make the apex `mf-demo.test` an alias A record for it, so that the bare domain name reaches the balancer.

      Take the DNS name and the hosted zone id of the balancer from the API, do not type them from memory. Turn on health evaluation. An alias record carries no TTL and no value list of its own, and `www` must stay the plain A record from the previous task.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      r53 = c("route53")
      def nm(s): return s.rstrip(".").lower()
      zs = [z for z in r53.list_hosted_zones()["HostedZones"] if nm(z["Name"]) == "mf-demo.test"]
      if len(zs) != 1: fail("need exactly one hosted zone named mf-demo.test, found %d" % len(zs))
      ZID = zs[0]["Id"]
      def recs(name, typ):
          out, kw = [], {}
          while True:
              p = r53.list_resource_record_sets(HostedZoneId=ZID, **kw)
              out += p["ResourceRecordSets"]
              if not p.get("IsTruncated"): break
              kw = {"StartRecordName": p["NextRecordName"], "StartRecordType": p["NextRecordType"]}
          return [x for x in out if nm(x["Name"]) == nm(name) and x["Type"] == typ]
      def vals(x): return sorted(v["Value"] for v in x.get("ResourceRecords", []))
      def one(name, typ):
          l = recs(name, typ)
          if len(l) != 1: fail("expected exactly one %s record for %s, found %d" % (typ, name, len(l)))
          return l[0]
      lb = [x for x in c("elbv2").describe_load_balancers()["LoadBalancers"] if x["LoadBalancerName"] == "edge-alb"]
      if not lb: fail("load balancer edge-alb not found")
      lb = lb[0]
      a = one("mf-demo.test", "A")
      at = a.get("AliasTarget")
      if not at: fail("the apex A record must be an alias record (AliasTarget), not a list of addresses")
      if "ResourceRecords" in a or "TTL" in a: fail("an alias record has no TTL and no ResourceRecords")
      dn = nm(at["DNSName"])
      if dn.startswith("dualstack."): dn = dn[len("dualstack."):]
      if dn != nm(lb["DNSName"]): fail("the alias must point at the DNS name of edge-alb: %s" % lb["DNSName"])
      if at["HostedZoneId"] != lb["CanonicalHostedZoneId"]: fail("the alias HostedZoneId must be the balancer's canonical hosted zone id")
      if at["EvaluateTargetHealth"] is not True: fail("EvaluateTargetHealth must be true")
      w = one("www.mf-demo.test", "A")
      if "AliasTarget" in w or not w.get("ResourceRecords"): fail("www must stay a plain A record")
      PY
    hint_context: |
      Hint 1: The balancer has two values you need: `aws elbv2 describe-load-balancers --names edge-alb --query 'LoadBalancers[0].[DNSName,CanonicalHostedZoneId]' --output text`.
      Hint 2: In the change batch the alias goes in `AliasTarget` instead of `TTL` and `ResourceRecords`: `{"Name": "mf-demo.test", "Type": "A", "AliasTarget": {"HostedZoneId": "...", "DNSName": "...", "EvaluateTargetHealth": true}}`. Note that `HostedZoneId` here is the zone of the balancer, not your own zone.
      Hint 3: Build the JSON with shell variables filled from the command in hint 1 and apply it with `aws route53 change-resource-record-sets --hosted-zone-id YOURZONE --change-batch file://alias.json`. Use UPSERT so a rerun is safe.
    explanation_context: |
      An alias record is a Route 53 extension: it answers like an A record but is resolved on the provider's side to the current addresses of an AWS resource such as a load balancer, a CloudFront distribution or an S3 website. That solves two problems a CNAME has. It is allowed at the apex, and it is free of per-query charges and TTL surprises, because the target's own addresses can change at any moment without your record changing. The record needs the target's DNS name and the hosted zone id that the target lives in (the balancer's canonical zone id), which is why the check compares both with what the load balancer API reports. With `EvaluateTargetHealth` set, Route 53 stops answering with a target that the service reports as unhealthy, which becomes important in failover setups.
    solution_script: |
      Z=$(aws route53 list-hosted-zones-by-name --dns-name mf-demo.test --query 'HostedZones[0].Id' --output text)
      purge() {
        aws route53 list-resource-record-sets --hosted-zone-id $Z --output json | jq -c --arg n "$1." --arg t "$2" '.ResourceRecordSets[] | select(.Name == $n and .Type == $t)' |
        while read -r rr; do aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "{\"Changes\":[{\"Action\":\"DELETE\",\"ResourceRecordSet\":$rr}]}" >/dev/null; done
      }
      put() { aws route53 change-resource-record-sets --hosted-zone-id $Z --change-batch "$1" >/dev/null; }
      read -r DNS HZ < <(aws elbv2 describe-load-balancers --names edge-alb --query 'LoadBalancers[0].[DNSName,CanonicalHostedZoneId]' --output text)
      purge mf-demo.test A
      put "{\"Changes\":[{\"Action\":\"UPSERT\",\"ResourceRecordSet\":{\"Name\":\"mf-demo.test\",\"Type\":\"A\",\"AliasTarget\":{\"HostedZoneId\":\"$HZ\",\"DNSName\":\"$DNS\",\"EvaluateTargetHealth\":true}}}]}"
  - id_key: weighted
    title: Send ten percent of traffic to a canary with weighted records
    points: 25
    is_stateful: true
    description: |
      Create a weighted routing split for `api.mf-demo.test` (type A, TTL 60 on both records):

      - set identifier `stable`, weight 90, value `203.0.113.30`
      - set identifier `canary`, weight 10, value `203.0.113.31`

      There must be exactly these two A records for the name `api`, and no other routing policy on them.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      r53 = c("route53")
      def nm(s): return s.rstrip(".").lower()
      zs = [z for z in r53.list_hosted_zones()["HostedZones"] if nm(z["Name"]) == "mf-demo.test"]
      if len(zs) != 1: fail("need exactly one hosted zone named mf-demo.test, found %d" % len(zs))
      ZID = zs[0]["Id"]
      def recs(name, typ):
          out, kw = [], {}
          while True:
              p = r53.list_resource_record_sets(HostedZoneId=ZID, **kw)
              out += p["ResourceRecordSets"]
              if not p.get("IsTruncated"): break
              kw = {"StartRecordName": p["NextRecordName"], "StartRecordType": p["NextRecordType"]}
          return [x for x in out if nm(x["Name"]) == nm(name) and x["Type"] == typ]
      def vals(x): return sorted(v["Value"] for v in x.get("ResourceRecords", []))
      def one(name, typ):
          l = recs(name, typ)
          if len(l) != 1: fail("expected exactly one %s record for %s, found %d" % (typ, name, len(l)))
          return l[0]
      l = recs("api.mf-demo.test", "A")
      if len(l) != 2: fail("expected exactly two A records for api.mf-demo.test, found %d" % len(l))
      by = {x.get("SetIdentifier"): x for x in l}
      if set(by) != {"stable", "canary"}: fail("the set identifiers must be stable and canary")
      for sid, wt, ip in (("stable", 90, "203.0.113.30"), ("canary", 10, "203.0.113.31")):
          x = by[sid]
          if x.get("Weight") != wt: fail("%s must have weight %d, found %s" % (sid, wt, x.get("Weight")))
          if vals(x) != [ip]: fail("%s must point at %s" % (sid, ip))
          if x.get("TTL") != 60: fail("%s must have TTL 60" % sid)
          if "Failover" in x or "Region" in x or "GeoLocation" in x or "AliasTarget" in x: fail("%s must use only the weighted policy" % sid)
      PY
    hint_context: |
      Hint 1: Records that share one name and type are told apart by `SetIdentifier`. Add `"Weight": N` to make each one weighted.
      Hint 2: `{"Name": "api.mf-demo.test", "Type": "A", "SetIdentifier": "stable", "Weight": 90, "TTL": 60, "ResourceRecords": [{"Value": "203.0.113.30"}]}`, and a second record that differs in identifier, weight and value.
      Hint 3: Put both records in one change batch with action `UPSERT`. List them back with `aws route53 list-resource-record-sets --hosted-zone-id ZONE --query "ResourceRecordSets[?Name=='api.mf-demo.test.']"`.
    explanation_context: |
      With weighted routing a resolver query for the name is answered with one of the records at random, in proportion to the weights: 90 and 10 sum to 100, so about one answer in ten is the canary. The weights are relative, not percentages, so 9 and 1 behave the same. This is a cheap canary release or a gradual migration: raise the canary's weight in steps, and set it to 0 to stop sending traffic without deleting the record. A low TTL matters here, because every resolver caches its own pick for that long; with a one-day TTL a change of weights would take a day to be visible. The set identifier is the unique key of a record inside a policy group, which is why two records with the same name and type are allowed.
    solution_script: |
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
  - id_key: failover
    title: Fail over from a primary with a health check to a secondary
    points: 25
    is_stateful: true
    description: |
      Build an active-passive pair for `shop.mf-demo.test` (type A, TTL 60 on both):

      - set identifier `primary`, failover role PRIMARY, value `203.0.113.40`, tied to a health check you create: type HTTP, address `203.0.113.40`, port 80, path `/healthz`
      - set identifier `secondary`, failover role SECONDARY, value `203.0.113.41`, no health check

      Route 53 answers with the primary while its health check passes, and with the secondary when it fails.
    verification_script: |
      export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
      curl -sf -m 2 $AWS_ENDPOINT_URL/moto-api/ >/dev/null || { echo "moto is not running: start it with: moto_server -H 127.0.0.1 -p 5566 &"; exit 1; }
      /opt/moto/bin/python - <<'PY'
      import boto3, os, sys
      EP = os.environ["AWS_ENDPOINT_URL"]
      def c(s): return boto3.client(s, endpoint_url=EP)
      def fail(m):
          print(m); sys.exit(1)
      r53 = c("route53")
      def nm(s): return s.rstrip(".").lower()
      zs = [z for z in r53.list_hosted_zones()["HostedZones"] if nm(z["Name"]) == "mf-demo.test"]
      if len(zs) != 1: fail("need exactly one hosted zone named mf-demo.test, found %d" % len(zs))
      ZID = zs[0]["Id"]
      def recs(name, typ):
          out, kw = [], {}
          while True:
              p = r53.list_resource_record_sets(HostedZoneId=ZID, **kw)
              out += p["ResourceRecordSets"]
              if not p.get("IsTruncated"): break
              kw = {"StartRecordName": p["NextRecordName"], "StartRecordType": p["NextRecordType"]}
          return [x for x in out if nm(x["Name"]) == nm(name) and x["Type"] == typ]
      def vals(x): return sorted(v["Value"] for v in x.get("ResourceRecords", []))
      def one(name, typ):
          l = recs(name, typ)
          if len(l) != 1: fail("expected exactly one %s record for %s, found %d" % (typ, name, len(l)))
          return l[0]
      l = recs("shop.mf-demo.test", "A")
      if len(l) != 2: fail("expected exactly two A records for shop.mf-demo.test, found %d" % len(l))
      by = {x.get("SetIdentifier"): x for x in l}
      if set(by) != {"primary", "secondary"}: fail("the set identifiers must be primary and secondary")
      p, s = by["primary"], by["secondary"]
      if p.get("Failover") != "PRIMARY" or s.get("Failover") != "SECONDARY": fail("primary needs Failover PRIMARY and secondary needs Failover SECONDARY")
      if vals(p) != ["203.0.113.40"] or vals(s) != ["203.0.113.41"]: fail("primary must point at 203.0.113.40 and secondary at 203.0.113.41")
      if p.get("TTL") != 60 or s.get("TTL") != 60: fail("both records need TTL 60")
      if "Weight" in p or "Weight" in s: fail("failover records must not also be weighted")
      if s.get("HealthCheckId"): fail("the secondary should not have a health check")
      hid = p.get("HealthCheckId")
      if not hid: fail("the primary record needs a health check (HealthCheckId)")
      try: h = r53.get_health_check(HealthCheckId=hid)["HealthCheck"]["HealthCheckConfig"]
      except Exception: fail("the health check of the primary record does not exist")
      if h.get("Type") != "HTTP" or h.get("IPAddress") != "203.0.113.40" or h.get("Port") != 80 or h.get("ResourcePath") != "/healthz":
          fail("the health check must be HTTP to 203.0.113.40 port 80 path /healthz")
      PY
    hint_context: |
      Hint 1: Create the health check first: `aws route53 create-health-check --caller-reference shop-1 --health-check-config file://hc.json`. It prints an `Id`.
      Hint 2: The config is `{"Type": "HTTP", "IPAddress": "203.0.113.40", "Port": 80, "ResourcePath": "/healthz"}`. `--caller-reference` must be a unique string; a repeated one returns the first health check again.
      Hint 3: In the change batch add `"SetIdentifier": "primary", "Failover": "PRIMARY", "HealthCheckId": "<the Id>"` to the first record and `"SetIdentifier": "secondary", "Failover": "SECONDARY"` to the second.
    explanation_context: |
      Failover routing is active-passive: all queries get the primary record as long as its health check is healthy, and the secondary only when it is not. The health check is run by Route 53 from outside your network, which is why it needs a reachable address, a port and, for HTTP, a path that returns success quickly (a dedicated `/healthz` rather than the home page). The secondary is often a static maintenance page or a standby region. TTL is the other half of the design: after a failure resolvers keep the old answer for up to the TTL, so a 60 second TTL bounds the user-visible delay to about the health check detection time plus 60 seconds. Weighted, latency, geolocation and failover records are all policy variants of the same record set model: the same name and type with different set identifiers.
    solution_script: |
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
---

Every request starts with a name lookup. DNS turns `www.example.com` into an address, and who answers, how long the answer may be cached and which of several answers you get are all things you configure. Today you work with Route 53 in the local moto mock, so nothing touches a real domain. If a command cannot connect, start the mock with `moto_server -H 127.0.0.1 -p 5566 &`; its state lives in memory only.

## Zones, records and TTL

A **hosted zone** holds the records for one domain. The zone `mf-demo.test` was created for you, with its automatic `NS` and `SOA` records. Every other record has a **name**, a **type**, a **TTL** and one or more values. The types you meet daily: `A` (name to IPv4 address), `AAAA` (IPv6), `CNAME` (name to another name), `MX` (mail servers, with a priority), `TXT` (free text: SPF, domain ownership proofs) and `NS` (who is authoritative).

```bash
ZONE=$(aws route53 list-hosted-zones-by-name --dns-name mf-demo.test --query 'HostedZones[0].Id' --output text)
aws route53 list-resource-record-sets --hosted-zone-id $ZONE
aws route53 change-resource-record-sets --hosted-zone-id $ZONE --change-batch file://changes.json
```

Records change through **change batches**: a list of `CREATE`, `DELETE` or `UPSERT` actions applied together. `UPSERT` means "make it so": it creates the record or replaces the one with the same name and type, which makes scripts safe to repeat.

The **TTL** (time to live) tells resolvers how many seconds they may reuse an answer. A long TTL is cheap and fast, a short TTL lets changes show up quickly. Before moving a service to a new address, lower the TTL first and wait out the old one; after the move, raise it again. A **CNAME** makes one name an alias for another, and must be the only record at its name, so it can never sit at the zone apex (the bare `mf-demo.test`) next to the mandatory `NS` and `SOA` records.

[[lab-task:1]]

## Alias records

The apex often has to point at a load balancer or a CDN, and those only give you a DNS name, never a fixed address. A CNAME is not allowed there. Route 53's answer is the **alias record**: it is typed `A` (or `AAAA`) but instead of values it names an AWS resource, and Route 53 resolves it to the resource's current addresses itself.

```bash
aws elbv2 describe-load-balancers --names edge-alb --query 'LoadBalancers[0].[DNSName,CanonicalHostedZoneId]' --output text
# AliasTarget: {"HostedZoneId": <the balancer's zone>, "DNSName": <the balancer's name>, "EvaluateTargetHealth": true}
```

Alias records have no TTL of their own, cost nothing per query for AWS targets, and can be used at the apex. `HostedZoneId` inside the alias is the zone where the target lives, not your zone. With `EvaluateTargetHealth` Route 53 stops returning a target the service reports as unhealthy.

[[lab-task:2]]

## Weighted routing

By default a name has one answer. A **routing policy** lets several records share a name and type, told apart by a `SetIdentifier`. Weighted, latency, geolocation and failover are variants of the same idea.

**Weighted** routing hands out answers in proportion to the weights, which makes canary releases and gradual migrations a configuration change: start the new version at weight 1, raise it in steps, and set it to 0 for a rollback. The weights are relative shares, so 90 and 10 behave like 9 and 1.

```bash
# two records, same name and type, different SetIdentifier and Weight
aws route53 list-resource-record-sets --hosted-zone-id $ZONE --query "ResourceRecordSets[?Name=='api.mf-demo.test.']"
```

Keep the TTL low on any record that has a routing policy: resolvers cache their own pick for the TTL, so it sets how fast a weight change reaches users.

[[lab-task:3]]

## Failover and health checks

**Failover** routing is active-passive: queries get the primary record while its **health check** passes, and the secondary when it fails. A health check is made by Route 53 itself against an address, a port and (for HTTP) a path; point it at a cheap `/healthz`, not the home page. The primary record names its check through `HealthCheckId`.

```bash
aws route53 create-health-check --caller-reference shop-1 \
  --health-check-config '{"Type":"HTTP","IPAddress":"203.0.113.40","Port":80,"ResourcePath":"/healthz"}'
```

The user-visible delay after a failure is about the detection time of the health check plus the record's TTL, so the TTL belongs in the design.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d81-q1", "type": "mcq",
    "prompt": "A team must make the bare domain example.com point at a load balancer that only has a DNS name. Which record do they use, and why?",
    "options": [
      {"id": "a", "text": "An alias A record, because a CNAME is not allowed at the zone apex"},
      {"id": "b", "text": "A CNAME record, because it always works for any name"},
      {"id": "c", "text": "A TXT record containing the balancer's name"},
      {"id": "d", "text": "An MX record with priority 0"}
    ],
    "correct": "a",
    "explanation": "A CNAME must be the only record at its name, and the apex always carries NS and SOA records. An alias is resolved by the provider to the target's addresses and is allowed at the apex." },
  { "id": "d81-q2", "type": "mcq",
    "prompt": "A website moves to a new server tonight. Its A record has a TTL of 86400. What is the best preparation?",
    "options": [
      {"id": "a", "text": "Lower the TTL (for example to 60) at least a day before the move, then change the address, then raise the TTL again"},
      {"id": "b", "text": "Change the address now and flush the DNS server"},
      {"id": "c", "text": "Raise the TTL so that resolvers ask less often"},
      {"id": "d", "text": "Delete the record and recreate it after the move"}
    ],
    "correct": "a",
    "explanation": "Resolvers keep the old answer for up to the TTL, and you cannot flush other people's caches. Lowering the TTL beforehand makes the old answer expire quickly when the address changes." },
  { "id": "d81-q3", "type": "mcq",
    "prompt": "You want a new version of a service to receive about 5 percent of lookups, with an instant way back. Which setup fits?",
    "options": [
      {"id": "a", "text": "Two weighted records of the same name, weights 95 and 5, and set the new one's weight to 0 to roll back"},
      {"id": "b", "text": "Two failover records, the new one as the secondary"},
      {"id": "c", "text": "One CNAME that you edit by hand every hour"},
      {"id": "d", "text": "Two A records with different TTLs"}
    ],
    "correct": "a",
    "explanation": "Weights are relative shares of the answers. A failover secondary is used only when the primary is unhealthy, and TTLs do not split traffic." }
] }
```
