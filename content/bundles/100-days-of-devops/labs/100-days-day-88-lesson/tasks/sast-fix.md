The service in `/home/labuser/work/day-88/svc` has code that your three rules flag. Fix the code (do not edit `test_svc.py`):

- `tools.file_size` must not use a shell
- `config.load` must not run arbitrary code from a YAML file
- `auth.fingerprint` and `auth.etag` must use SHA-256

`cd svc && python3 -m unittest` must pass, and the check scans with `nosemgrep` comments disabled.
