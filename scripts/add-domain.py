#!/usr/bin/env python3
"""Publish a domain on the ideapad cluster through the Cloudflare Tunnel.

    export CLOUDFLARE_API_TOKEN=$(cat <secrets dir>/CLOUDFLARE_API_TOKEN)
    export TURNSTILE_SITE_KEY=<public site key>
    export JENKINS_URL=http://ideapad:8080 JENKINS_USER=<user> JENKINS_TOKEN=<api token>
    scripts/add-domain.py example.com [--skip-deploy]

Idempotent; safe to re-run. Does, in order:
  1. Cloudflare zone (created if missing) and its nameservers
  2. tunnel ingress rule: <domain> and www.<domain> -> Traefik (plain HTTP)
  3. proxied DNS records for the apex and www pointing at the tunnel
  4. www -> apex 301 redirect rule
  5. the domain on the Turnstile widget's allowed hostnames
  6. queue the Jenkins job (DEPLOY_ENV=ideapad, PUBLIC_HOST=<domain>): it rebuilds the
     frontend with the domain baked in and helm-upgrades the cluster
Then prints what no API can do: nameservers at the registrar, Google and GitHub OAuth URIs.

Token scopes: Account Settings:Read, Cloudflare Tunnel:Edit, Turnstile:Edit,
Zone:Edit, DNS:Edit, Single Redirect:Edit (zone rulesets).
"""
import argparse
import base64
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request

API = "https://api.cloudflare.com/client/v4"
TRAEFIK = "http://traefik.kube-system.svc.cluster.local:80"
CATCH_ALL = {"service": "http_status:404"}


def cf(method, path, body=None):
    req = urllib.request.Request(
        API + path,
        method=method,
        data=json.dumps(body).encode() if body is not None else None,
        headers={"Authorization": f"Bearer {os.environ['CLOUDFLARE_API_TOKEN']}", "Content-Type": "application/json"},
    )
    try:
        with urllib.request.urlopen(req, timeout=30) as r:
            out = json.load(r)
    except urllib.error.HTTPError as e:
        out = json.load(e)
    if not out.get("success"):
        raise RuntimeError(f"{method} {path}: {out.get('errors')}")
    return out["result"]


def ensure_zone(account, domain):
    zones = cf("GET", f"/zones?name={domain}&account.id={account}")
    zone = zones[0] if zones else cf("POST", "/zones", {"name": domain, "account": {"id": account}, "type": "full"})
    return zone["id"], zone["status"], zone["name_servers"]


def ensure_ingress(account, tunnel, hostnames):
    path = f"/accounts/{account}/cfd_tunnel/{tunnel}/configurations"
    config = (cf("GET", path) or {}).get("config") or {}
    rules = [r for r in config.get("ingress", []) if "hostname" in r]
    have = {r["hostname"]: r for r in rules}
    for h in hostnames:
        have[h] = {"hostname": h, "service": TRAEFIK}
    config["ingress"] = list(have.values()) + [CATCH_ALL]
    cf("PUT", path, {"config": config})


def ensure_cname(zone, name, target):
    body = {"type": "CNAME", "name": name, "content": target, "proxied": True, "ttl": 1}
    existing = cf("GET", f"/zones/{zone}/dns_records?name={name}")
    if existing:
        cf("PUT", f"/zones/{zone}/dns_records/{existing[0]['id']}", body)
    else:
        cf("POST", f"/zones/{zone}/dns_records", body)


def ensure_www_redirect(zone, domain):
    phase = f"/zones/{zone}/rulesets/phases/http_request_dynamic_redirect/entrypoint"
    try:
        rules = [r for r in cf("GET", phase).get("rules", []) if r.get("description") != "www-to-apex"]
    except RuntimeError:  # no entrypoint ruleset yet
        rules = []
    rules.append({
        "description": "www-to-apex",
        "expression": f'(http.host eq "www.{domain}")',
        "action": "redirect",
        "action_parameters": {"from_value": {
            "status_code": 301,
            "preserve_query_string": True,
            "target_url": {"expression": f'concat("https://{domain}", http.request.uri.path)'},
        }},
    })
    cf("PUT", phase, {"rules": rules})


def ensure_turnstile_host(account, sitekey, domain):
    path = f"/accounts/{account}/challenges/widgets/{sitekey}"
    widget = cf("GET", path)
    domains = sorted(set(widget["domains"]) | {domain})
    cf("PUT", path, {"name": widget["name"], "mode": widget["mode"], "domains": domains})


def trigger_jenkins(domain, site_key):
    """Queue the mindforge job: it builds the images with the domain baked in and helm-upgrades."""
    base = os.environ["JENKINS_URL"].rstrip("/")
    params = urllib.parse.urlencode({
        "DEPLOY_ENV": "ideapad", "PUBLIC_HOST": domain, "TURNSTILE_SITE_KEY": site_key, "GOOGLE_OAUTH_ENABLED": "true"})
    token = base64.b64encode(f"{os.environ['JENKINS_USER']}:{os.environ['JENKINS_TOKEN']}".encode()).decode()
    req = urllib.request.Request(f"{base}/job/mindforge/buildWithParameters?{params}", method="POST",
                                 headers={"Authorization": f"Basic {token}"})
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.headers.get("Location", "")


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("domain")
    p.add_argument("--tunnel-name", default=os.environ.get("TUNNEL_NAME", "sadhaklab"))
    p.add_argument("--widget-name", default=os.environ.get("TURNSTILE_WIDGET", "mindforge"))
    p.add_argument("--skip-deploy", action="store_true", help="Cloudflare side only; do not queue the Jenkins build")
    a = p.parse_args()
    required = ["CLOUDFLARE_API_TOKEN", "TURNSTILE_SITE_KEY"] + ([] if a.skip_deploy else ["JENKINS_URL", "JENKINS_USER", "JENKINS_TOKEN"])
    for var in required:
        if not os.environ.get(var):
            sys.exit(f"set {var}")

    account = cf("GET", "/accounts")[0]["id"]
    tunnel = next(t for t in cf("GET", f"/accounts/{account}/cfd_tunnel?is_deleted=false&name={a.tunnel_name}"))["id"]
    zone, status, nameservers = ensure_zone(account, a.domain)
    www = f"www.{a.domain}"
    ensure_ingress(account, tunnel, [a.domain, www])
    for name in (a.domain, www):
        ensure_cname(zone, name, f"{tunnel}.cfargotunnel.com")
    ensure_www_redirect(zone, a.domain)
    sitekey = next(w["sitekey"] for w in cf("GET", f"/accounts/{account}/challenges/widgets") if w["name"] == a.widget_name)
    ensure_turnstile_host(account, sitekey, a.domain)
    print(f"cloudflare: zone {status}, tunnel route, DNS, www redirect, Turnstile host done")

    if not a.skip_deploy:
        print("jenkins: build queued", trigger_jenkins(a.domain, os.environ["TURNSTILE_SITE_KEY"]))

    print(f"""
Manual steps (no API exists):
  1. Registrar: set nameservers to {', '.join(nameservers)}  (zone is {status}; Cloudflare flips to active on its own)
  2. Google Cloud console > Auth Platform > Clients > MindForge:
       Authorized JavaScript origin   https://{a.domain}
       Authorized redirect URI        https://{a.domain}/api/auth/google/callback
  3. GitHub OAuth app (only if GitHub sign-in is enabled): callback https://{a.domain}/api/auth/github/callback""")


if __name__ == "__main__":
    main()
