import { getCurrentUser } from "@/lib/server/auth";
import { AdaptiveShell } from "@/components/layout/adaptive-shell";
import { AnonProgressMigrator } from "@/components/courses/anon-progress-migrator";

export default async function AppLayout({ children }: { children: React.ReactNode }) {
  const user = await getCurrentUser();
  return (
    <>
      <AnonProgressMigrator user={user} />
      <AdaptiveShell user={user}>{children}</AdaptiveShell>
    </>
  );
}
