import { redirect } from "next/navigation";

import ROUTES from "@/lib/routes";

// Staff management moved into the Users page; keep old links working.
export default function PlatformStaffRedirect() {
  redirect(ROUTES.PLATFORM_USERS);
}
