cd ~/work && cat > answers/ir-report.md <<'R'
## Detection
Beaconing from web01 to 45.77.10.9 found by hunting; web shell and SSH brute force in logs.
## Containment
Isolated web01 from the network, blocked 45.77.10.9 at the firewall, disabled deploy.
## Eradication
Removed cron downloader, attacker SSH key, UID 0 account sysupdate, web shell img.php and implant /tmp/.x/kworkerd (hash recorded).
## Recovery
Rebuild web01 from a clean image, rotate all credentials, restore from verified backup, monitor for the IOCs.
## Lessons learned
SSH keys only, block executable uploads, egress filtering, alert on new UID 0 accounts.
R
