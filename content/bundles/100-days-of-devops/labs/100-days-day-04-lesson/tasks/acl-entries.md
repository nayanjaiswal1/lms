Normal permissions cannot say "also let one specific user in". Use ACLs on the account `www-data`:

1. Give `www-data` **read-only** access to `report.txt`.
2. Give `www-data` read and write access by default to anything created in `inbox/` (a default ACL), without changing the file mode bits of `report.txt` for others.
