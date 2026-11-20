The CI runners only publish and fetch build artifacts in the bucket `build-artifacts`. Write the policy document to `/home/labuser/work/day-76/ci-policy.json` so that members of `ci-runners` can:

- read (`s3:GetObject`) and write (`s3:PutObject`) objects in `build-artifacts`
- list (`s3:ListBucket`) that one bucket

and nothing else. Create it as the managed policy `ci-artifacts` from the file and attach it to the group `ci-runners`.

The check evaluates what `ci-bot` can really do, using the policy stored in the API, against actions and resources you have not seen.
