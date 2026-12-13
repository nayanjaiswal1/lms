import { cookies } from "next/headers";

import { PublicShell } from "@/components/layout/public-shell";

export default async function SiteLayout({ children }: { children: React.ReactNode }) {
  const jar = await cookies();
  const signedIn = Boolean(jar.get("access_token")?.value || jar.get("refresh_token")?.value);
  return <PublicShell signedIn={signedIn}>{children}</PublicShell>;
}
