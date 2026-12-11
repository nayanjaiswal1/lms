## Scenario

`web01` ne raat bhar ajeeb harkatein kin. Tumhare paas `~/work/logs/` mein uska SSH log aur
nginx access log hai. Pata karo kaun andar aaya, kaise, aur kab.

```bash
cd ~/work
wc -l logs/*
head -3 logs/auth.log logs/access.log
```

## Task 1: password guessing

[[lab-task:1]]

## Task 2: success

[[lab-task:2]]

## Task 3: timeline

[[lab-task:3]]

## Task 4: SQL injection

[[lab-task:4]]

## Task 5: web shell

[[lab-task:5]]

Deploy login ke theek baad wali `sudo ... cat /etc/shadow` line pe dhyaan do: do alag attackers,
ya ek attacker ke andar aane ke do raaste. Dono hi surat mein, dono raaste band karne hain.
