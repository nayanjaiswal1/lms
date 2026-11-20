In `/home/labuser/work/day-85/stack` write a Terraform configuration that builds, in the moto mock:

- the `aws` provider pointed at moto: region `us-east-1`, the dummy keys `test`/`test`, the three `skip_` flags that stop it from looking for a real account, `s3_use_path_style`, and an explicit `endpoints` block for `s3` and `sqs` (`http://127.0.0.1:5566`). Do not rely on environment variables for the endpoint.
- a string variable `env` with the default `dev`
- the bucket `mf-<env>-data` with versioning `Enabled` (versioning is its own resource)
- the queue `mf-<env>-jobs` with a visibility timeout of 60 seconds and the tag `Env` set to the environment
- two outputs: `bucket` (the bucket name) and `queue_url`

Build every name from `var.env`; no literal `mf-dev` in the configuration. Run `terraform init` and `terraform apply`. The aws provider is big, so each terraform command takes 15 to 30 seconds.

The check reads the state Terraform wrote and asks the mock what really exists.
