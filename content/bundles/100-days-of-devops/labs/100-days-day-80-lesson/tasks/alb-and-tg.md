A network `lb-vpc` with two subnets (`lb-a`, `lb-b`, different zones) and the security group `lb-sg` already exist, and two app servers `app-1` and `app-2` run there (tag `Role=app`).

Create:

- the target group `web-tg`: protocol HTTP, port 8080, type `instance`, in `lb-vpc`, health check path `/healthz` expecting HTTP 200
- an application load balancer `web-alb`, internet-facing, in BOTH subnets `lb-a` and `lb-b`, with the security group `lb-sg`
