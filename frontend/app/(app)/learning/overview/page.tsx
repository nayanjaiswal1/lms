import { redirect } from "next/navigation";

import ROUTES from "@/lib/routes";

// Overview is a modal only. A direct visit or refresh lands on the notebook, which reopens it.
export default function OverviewPage() {
  redirect(`${ROUTES.LEARNING_SUBJECTS}?open=overview`);
}
