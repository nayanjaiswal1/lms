Add `.gitea/workflows/matrix.yml` (on every push) with one job `test` that checks the code out and runs `./check.sh` with the environment variables `TZ` and `MODE` taken from a **matrix**:

- `tz`: `UTC`, `Asia/Kolkata`, `America/New_York`
- `mode`: `fast`, `strict`
- **exclude** the combination `America/New_York` + `strict`
- **include** one extra combination: `Pacific/Auckland` + `fast`

That makes six jobs. Name the matrix keys `tz` and `mode`. Push and wait for the run to finish; `check.sh` has a bug that fails one combination, so the run is red. Do not fix it.
