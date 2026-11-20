Now the accident. Run `./oops.sh`: after your backup, 5 new customers sign up, and then somebody runs a `DELETE` that removes most of the `orders` rows (it only runs once a backup exists).

Bring `orders` back to exactly its original content **without losing the 5 customers who signed up after the backup**. That rules out restoring the whole database over the live one: restore only the table `orders` from `backups/shop.dump`.
