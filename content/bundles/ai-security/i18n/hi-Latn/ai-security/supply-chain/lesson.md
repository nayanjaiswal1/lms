## Scenario

Ek data scientist ne ShopX ke review classifier ke liye teen models `~/work/models/` mein
download kiye, ek published hash manifest ke saath. Kuch bhi load hone se pehle tum unhe check
karte ho. Phir `~/work/logs/` ke prompt logs theek karte ho.

Is lab mein in files pe kabhi `pickle.load` mat chalana.

```bash
cd ~/work
ls -l models
python3 -m pickletools models/sentiment.pkl | head -20
```

## Task 1: jaal dhoondho

[[lab-task:1]]

## Task 2: payload

[[lab-task:2]]

## Task 3: integrity

[[lab-task:3]]

## Task 4: automate karo

[[lab-task:4]]

## Task 5: redact karo

[[lab-task:5]]

```bash
python3 -c "import sys; sys.path.insert(0,'.'); from fixme.redact import redact; [print(redact(l), end='') for l in open('logs/prompts.log')]"
```
