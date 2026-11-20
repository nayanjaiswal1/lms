Create the bucket `mf-assets` and turn on versioning. Upload `/home/labuser/work/day-77/app.json` as the key `config/app.json`. Then change the value of `release` in the local file to a different number, edit nothing else, and upload it to the same key again.

The bucket must end up with at least two stored versions of `config/app.json` that differ, and the newest one must be the current content of the local file.
