import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

// Merged into /tickets; keep old links working.
export default function Page() {
  redirect(ROUTES.MENTORING_TICKETS);
}
