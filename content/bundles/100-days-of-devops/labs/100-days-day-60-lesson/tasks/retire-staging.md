Staging is no longer needed. Destroy everything in the `staging` workspace, switch to another workspace, and delete the `staging` workspace itself. `dev` and `prod` must be untouched, and you must not be left in `staging`.
(The `banner` resource exists only in `dev` and `prod`; give `-var-file` or a `-var banner=x` flag if Terraform asks for it while destroying `staging`.)
