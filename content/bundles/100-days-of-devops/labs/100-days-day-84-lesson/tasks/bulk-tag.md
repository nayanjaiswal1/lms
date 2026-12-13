`/home/labuser/work/day-84/owners.csv` says which team and cost center own each non-compliant resource (the first column is an instance name, an instance id or a bucket name). Bring every resource you listed up to the standard:

- set `Team` and `CostCenter` to the values in the file
- remove any wrongly spelled tag key you find (for example `team` instead of `Team`)
- keep every other tag a resource already has (`Name`, `Env`, ...)
- do not touch the resources that already comply

Remember how S3 tagging works: writing tags to a bucket replaces its whole tag set.
