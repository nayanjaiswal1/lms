## Scenario

ShopX ke payment processor ne report kiya ki ShopX pe use hue cards ka galat istemaal ho raha hai.
Network team ne server network ka traffic `~/work/incident.pcap` mein capture kiya.
Is course ki har cheez use karke pata karo ki kya hua.

```bash
cd ~/work
capinfos incident.pcap
tshark -r incident.pcap -q -z conv,ip
```

## Task 1: recon

[[lab-task:1]]

## Task 2: scan ke results

[[lab-task:2]]

## Task 3: clear text

[[lab-task:3]]

## Task 4: bahar jaane ka raasta

[[lab-task:4]]

## Task 5: saboot

[[lab-task:5]]

## Report likho

Ab tumhare paas timeline hai: database ka scan, clear-text FTP login, aur card data ka DNS se
bahar jaana. Suggested fixes: database ko segment karo taaki sirf app tier us tak pahunche,
FTP ki jagah SFTP lagao, saara DNS company resolver se force karo aur lambe random labels pe
alert lagao, aur servers se seedha outbound DNS block karo.
