## Engagement

ShopX ne ek application server ka host security review maanga hai. Zaroori files ki copies
`~/work/box/` mein hain (iske andar ke paths server jaise hi hain, to `box/etc/crontab` hi
`/etc/crontab` hai), aur `~/work/suid-list.txt` server ki SUID listing hai.

```bash
cd ~/work
find box -type f | sort
ls -l box/opt/scripts/
cat box/etc/crontab
```

Ye kya karta hai: review karne wali har file list karta hai, scripts ki permissions dikhata hai, aur
system crontab print karta hai.

## Task 1: exposed secret

[[lab-task:1]]

## Task 2: writable root cron job

[[lab-task:2]]

## Task 3: risky sudo rule

[[lab-task:3]]

## Task 4: anjaan SUID binary

[[lab-task:4]]

## Task 5: remediate

[[lab-task:5]]

## Report likhna

Har finding ko chahiye: tumne kya dekha (evidence), ye kyun zaroori hai (impact), aur ise kaise
theek karein. Chapter 9 aisi findings ko report mein badalta hai.
