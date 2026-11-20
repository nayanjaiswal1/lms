Ship a change safely. The function must end with two published versions that differ in their configuration:

- one version published while `LOG_LEVEL=info` (the current, stable behaviour)
- one version published after you changed `LOG_LEVEL` to `debug` (the candidate)

Then create the alias `live` on `orders-fn` that sends 90 percent of traffic to the stable version and 10 percent (`0.1`) to the candidate. `$LATEST` ends up with `LOG_LEVEL=debug`.

Version numbers do not matter, what each version contains and where the alias points do.
