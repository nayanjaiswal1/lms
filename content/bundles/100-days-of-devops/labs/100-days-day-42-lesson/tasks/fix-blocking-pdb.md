A node upgrade is stuck: draining a node that runs `web` pods never finishes. Look at the budget `web-pdb` in namespace `d42` and its `ALLOWED DISRUPTIONS`.

Fix it so that exactly one or two of the three web pods may be disrupted at a time, but do not delete the budget and do not change what it selects.
