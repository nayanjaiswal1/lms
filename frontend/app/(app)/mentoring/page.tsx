import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

// Mentor overview and group list merged into the Groups page; keep old links working.
export default function Page() {
  redirect(ROUTES.GROUPS);
}
