Add `.gitea/workflows/suites.yml` (on every push) with a matrix job `suite` over `suite: [unit, integration]` and a final job `summary`.

- Each matrix leg runs `./tests/run.sh <suite>` and uploads the directory `report/` as an artifact whose name includes the suite: `report-unit` and `report-integration`. (Uploading both under one fixed name fails, because artifact names must be unique per run.)
- The `unit` suite fails on purpose. Make sure the `integration` leg still runs to completion.
- `summary` waits for all legs even if one failed, downloads **all** artifacts of the run into `all/` (leave `name` out) and prints one line `reports: ` followed by the names of the directories in `all/`.
