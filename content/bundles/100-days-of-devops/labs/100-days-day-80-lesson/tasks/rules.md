Create a second target group `api-tg` (HTTP, port 9090, in `lb-vpc`, health check `/healthz`). Then add two rules to the port 80 listener of `web-alb`:

- priority 10: requests whose path matches `/api/*` are forwarded to `api-tg`
- priority 5: requests whose path matches `/admin/*` get a fixed response with status 403, content type `text/plain` and body `denied`

Everything else must still go to `web-tg` through the default action.
