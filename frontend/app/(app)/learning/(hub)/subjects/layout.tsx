import { ACCESS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";

// The topic explorer lives in the My learning layout, docked at the top-left of every notebook page.
export default async function SubjectsLayout({ children }: { children: React.ReactNode }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  return children;
}
