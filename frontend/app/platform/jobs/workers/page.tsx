import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

// Worker health now lives on the Jobs page; keep old bookmarks working.
export default function PlatformWorkersRedirect() {
  redirect(ROUTES.PLATFORM_JOBS);
}
