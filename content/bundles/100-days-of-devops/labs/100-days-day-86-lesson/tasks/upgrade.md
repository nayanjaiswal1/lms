Read `scan.json` (for example `jq -r '.Results[].Vulnerabilities[] | [.PkgName, .InstalledVersion, .FixedVersion] | @tsv' scan.json`) and edit `app/requirements.txt` so a fresh scan finds no fixable HIGH or CRITICAL vulnerability.

Keep the same three packages, each pinned as `name==version`. Do not delete packages, and do not hide findings with an ignore file: the check scans with ignore files disabled.
