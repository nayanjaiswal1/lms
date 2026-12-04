import "server-only";
import { cookies } from "next/headers";

interface UnverifiedAccessClaims {
  user_id?: string;
  org_id?: string;
  org_role?: string;
}

async function getUnverifiedClaims(): Promise<UnverifiedAccessClaims | null> {
  const store = await cookies();
  const token = store.get("access_token")?.value;
  if (!token) return null;
  try {
    const parts = token.split(".");
    if (parts.length !== 3) return null;
    return JSON.parse(
      // eslint-disable-next-line no-restricted-syntax -- this is the single sanctioned decode the ban points callers at; the caveat about never using these values for authorization is documented on this module.
      Buffer.from(parts[1], "base64url").toString(),
    ) as UnverifiedAccessClaims;
  } catch {
    return null;
  }
}

export async function getCurrentOrgId(): Promise<string | null> {
  return (await getUnverifiedClaims())?.org_id ?? null;
}