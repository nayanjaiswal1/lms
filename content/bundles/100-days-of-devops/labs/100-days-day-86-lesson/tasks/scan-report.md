The folder `/home/labuser/work/day-86/app` is a small Python service. Run `trivy` on it as a filesystem scan and write the result as JSON to `/home/labuser/work/day-86/scan.json`.

Report only severities HIGH and CRITICAL, and only vulnerabilities that already have a fixed version available (`--ignore-unfixed`). The lab has no internet, so tell trivy not to update its database.

The check compares your report with its own scan of the original project.
