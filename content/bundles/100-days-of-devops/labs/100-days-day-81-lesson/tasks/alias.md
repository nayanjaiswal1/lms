The load balancer `edge-alb` already exists (`aws elbv2 describe-load-balancers`). Make the apex `mf-demo.test` an alias A record for it, so that the bare domain name reaches the balancer.

Take the DNS name and the hosted zone id of the balancer from the API, do not type them from memory. Turn on health evaluation. An alias record carries no TTL and no value list of its own, and `www` must stay the plain A record from the previous task.
