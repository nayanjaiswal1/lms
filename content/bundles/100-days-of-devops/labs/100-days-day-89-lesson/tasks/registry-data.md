Write `policy/registries.rego` (package `main`) that denies any container image (containers and init containers, Deployments and Pods) that does not start with one of the prefixes in `data.registries.allowed`. The list lives in `data/registries.json`, and conftest loads it with `--data data`.

The check swaps in different data files and expects your policy to follow them, so the list must not be written in the policy itself. A look-alike host such as `registry.example.test.evil.io/app` must not pass when the allowed prefix is `registry.example.test/`.
