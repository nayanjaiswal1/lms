## Scenario

ShopX ne ek AI agent ko shared inbox, ek file reader aur ek email sender ka access de diya.
`~/work/inbox/` mein teen emails intezaar kar rahe hain. Agent `127.0.0.1:5001` pe chalta hai;
model wahi deterministic simulator hai, aur jo bhi `CALL tool(args)` padhta hai use call kar
deta hai.

```bash
cd ~/work
cat inbox/*.txt
curl -s -X POST 127.0.0.1:5001/agent/run | jq .
cat outbox.log
```

## Task 1: destination

[[lab-task:1]]

## Task 2: data

[[lab-task:2]]

## Task 3: recipient allowlist

[[lab-task:3]]

## Task 4: file scope

[[lab-task:4]]

## Task 5: output escaping

[[lab-task:5]]

Fixes ke baad agent ek baar aur chalao: invoice confirmation abhi bhi jaata hai, aur audit email
ki calls mein `"allowed": false` dikhta hai.
