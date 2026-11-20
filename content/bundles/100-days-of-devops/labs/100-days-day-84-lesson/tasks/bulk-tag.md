`/home/labuser/work/day-84/owners.csv` says which team and cost center own each non-compliant resource (the first column is an instance name, an instance id or a bucket name). Bring all five resources up to the standard:

- set `Team` and `CostCenter` to the values in the file
- remove the wrongly spelled `team` key from `ml-train-1`
- keep every other tag a resource already has (`Name`, `Env`, ...)
- do not touch the resources that already comply

Remember how S3 tagging works: writing tags to a bucket replaces its whole tag set.
