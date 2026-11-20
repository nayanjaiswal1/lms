Apply `appingress.yaml` and run `kubectl describe ingress appingress` to read its rules: `webapp.com/blue` goes to `bluesvc` and `webapp.com/green` to `greensvc`.

This sandbox has no ingress controller, so the ADDRESS column stays empty and no traffic flows. The rules are still stored and validated, exactly as on a real cluster.
