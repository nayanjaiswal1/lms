## Scenario

Pichhle chapter ka alert A5 (ws-17 pe encoded PowerShell) ek vendor rule se aaya tha. Tumhara
lead chahta hai ki wo detection ab tumhari zimmedaari ho: ek din ke Sysmon data pe check karo
wo kaisi perform karti hai, phir behtar version likho.

```bash
cd ~/work
jq -c '{record_id,host,ParentImage,CommandLine}' events.jsonl | head
jq -r .ParentImage events.jsonl | sort | uniq -c | sort -rn
```

## Task 1: baseline

[[lab-task:1]]

## Task 2: Sigma

[[lab-task:2]]

## Task 3: code

[[lab-task:3]]

## Task 4: results

[[lab-task:4]]

## Task 5: scope

[[lab-task:5]]
