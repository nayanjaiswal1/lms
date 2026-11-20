The release `legacy` (chart in `legacy/`, namespace `d43`) runs nginx 1.25. Upgrade it to image tag `1.99` with `--set image.tag=1.99`. A tag like that does not exist, so pretend the upgrade is bad, and roll the release back to revision 1.

Do not uninstall it: the release history must show the upgrade and the rollback, and the Deployment must run nginx 1.25 again.
