Storage nobody uses still costs money. Clean up:

- delete every EBS volume that is `available` (not attached to anything) **unless** it has the tag `Keep=true`
- delete every snapshot tagged `Seed=1` whose `ExpireOn` date is before `2026-01-01`, **unless** it has the tag `Keep=true`
- never touch attached volumes or snapshots that have not expired

Then write the total size in GiB of the volumes you deleted (just the number) to `/home/labuser/work/day-84/saved-gb.txt`.
