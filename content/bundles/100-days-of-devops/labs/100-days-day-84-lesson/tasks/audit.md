The standard says every EC2 instance and every S3 bucket carries the tags `Team` and `CostCenter`, spelled exactly like that and with a non-empty value.

Find every instance and bucket that breaks it and write them to `/home/labuser/work/day-84/untagged.txt`, one per line: the instance id (`i-...`) for an instance, the bucket name for a bucket. Do not list resources that comply.

Watch out: the tagging API only lists resources that have at least one tag.
