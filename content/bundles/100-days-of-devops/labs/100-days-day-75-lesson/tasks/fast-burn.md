Write `/home/labuser/work/day-75/slo-rules.yml`, a Prometheus rules file with a group containing the alert `ErrorBudgetBurn`, label `severity: page`, for a 99.9 percent SLO over 30 days. It fires when the burn rate is above 14.4 over the last hour **and** above 14.4 over the last 5 minutes, using `http_requests_total` with `code=~"5.."` for errors, summed over the whole service so the alert carries no labels besides your own. Its `for` is at most a few minutes. The file must pass `promtool check rules`.


The checker replays six synthetic scenarios with `promtool test rules` (a quiet service, a sustained outage, an outage that just started, a two-minute spike, a recovered outage and a steady 1 percent error rate) and requires the alert to fire in exactly the right ones.
