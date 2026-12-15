# backend/internal/geo

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## geo.go

### `const iso3166Alpha2`

The 249 officially assigned ISO 3166-1 alpha-2 codes. User-assigned codes such as `XK` (Kosovo, which
Cloudflare sends) cannot be put in a rule. A request from such a country still has a known country, so it
misses any allow list and matches no block list.

### `func Middleware`

Runs in the router before `TrustedClientIPHeader` and `RealIP`, because those rewrite `RemoteAddr` to the
browser's address. The trust check has to see the real peer (cloudflared, traefik or the frontend pod). The
header is ignored from any other peer, so a client that reaches the origin directly cannot choose its
country. `XX` (Cloudflare: unknown) and `T1` (Tor) count as unknown.

### `func Decide`

The allow list is checked before the block list, so the "not available" message wins when both lists would
refuse. In practice they cannot overlap, because `NormalizeRules` refuses a code in both.

## geo_test.go

- `TestCountryListIsComplete`: the list has exactly 249 codes.
- `TestNormalizeRules`: codes are uppercased and de-duplicated; unknown codes and overlaps are refused.
- `TestDecide`: covers each branch of the rule and both unknown-country policies.
- `TestMiddlewareTrustsHeaderOnlyFromProxies`: the header is read only from a trusted peer, and `XX`/`T1`
  count as unknown.
