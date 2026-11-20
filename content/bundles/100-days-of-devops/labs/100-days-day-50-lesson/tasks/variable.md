Not everything is a secret. Create the repository **variable** `REGION` with the value `eu-west-1` through the API, and add `.gitea/workflows/show-vars.yml` (on every push) with a job `show` that prints `region=<value>` using the `vars` context (do not type the value in the YAML).

Push and wait for a green run. Unlike a secret, a variable's value is shown in the log.
