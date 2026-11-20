Write `policy/resources.rego` (package `main`): deny any container, including init containers and containers of bare Pods, that does not set both `resources.limits.cpu` and `resources.limits.memory`.

Then write `policy/resources_test.rego` with at least 5 unit tests (`opa test policy/resources.rego policy/resources_test.rego`). The check runs your tests against the correct policy and against five broken policies (denies nothing, denies everything, forgets memory, ignores init containers, ignores bare Pods). Your tests must fail on every broken one.

Tests should use `with input as ...` and compare counts (`count(deny) > 0`), not message text.
