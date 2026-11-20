In the VPC `mf-vpc` create two security groups:

- `web-sg`: allows TCP 80 and 443 from anywhere (`0.0.0.0/0`) and TCP 22 only from inside the VPC (`10.20.0.0/16`).
- `db-sg`: allows TCP 5432 only from members of `web-sg` (reference the group, not an address range), and nothing else inbound.

The check looks at the actual rules of the groups.
