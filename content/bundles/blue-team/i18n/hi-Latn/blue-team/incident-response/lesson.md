## Scenario

Chapter 4 mein mila beacon `web01` tak le jaata hai. Team ne use isolate kiya aur file-system
snapshot plus live-response output liya. Ye `~/work/box/` pe mounted hai, to `box/etc/passwd`
server ka `/etc/passwd` hai. Investigate karo, saboot bachao, safai karo aur report do.

```bash
cd ~/work/box
cat ir/ps.txt ir/ss.txt
find . -type f | sort
```

## Task 1: IOCs

[[lab-task:1]]

## Task 2: evidence

[[lab-task:2]]

## Task 3: persistence

[[lab-task:3]]

## Task 4: eradication

[[lab-task:4]]

## Task 5: report

[[lab-task:5]]
