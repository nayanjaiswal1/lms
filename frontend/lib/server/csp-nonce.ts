import "server-only";
import { headers } from "next/headers";

/** This request's CSP nonce (set by proxy.ts), for the few inline scripts we render ourselves; undefined outside a request. */
export async function getCspNonce(): Promise<string | undefined> {
  const csp = (await headers()).get("content-security-policy");
  return csp?.match(/'nonce-([^']+)'/)?.[1];
}
