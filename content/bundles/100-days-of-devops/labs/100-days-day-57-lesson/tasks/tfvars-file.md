Create `terraform.tfvars` in the project with `env = "staging"` and `port = 9090`, then apply, without passing any `-var` flags. `app.conf` must now say `env=staging` and `port=9090`.
