import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

// Mentor overview and batch list merged into the Batches page; keep old links working.
export default function Page() {
  redirect(ROUTES.COHORT_GROUPS);
}
