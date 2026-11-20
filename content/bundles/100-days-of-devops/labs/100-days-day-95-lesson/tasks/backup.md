A PostgreSQL server runs inside `/home/labuser/work/day-95/` (see `README.txt` for the connection variables). The database `shop` holds `customers` and `orders`.

Write `/home/labuser/work/day-95/backup.sh` (executable). Each run, relative to the script's own directory, it must:

1. write a **custom format** dump of `shop` to `backups/shop.dump` (write to a temporary name and `mv` it, so a crash never leaves a half written dump under the real name);
2. write `backups/shop.manifest` with exactly two lines, one per table, `TABLE COUNT MD5`, where MD5 is `select md5(string_agg(t::text, '|' order by id)) from TABLE t`:

```
orders 3000 <md5>
customers 200 <md5>
```

Run it once yourself so that `backups/shop.dump` exists. The check runs your script itself from a copy, restores the dump into a scratch database and compares it with the manifest and with the original data.
