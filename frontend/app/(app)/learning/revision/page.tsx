import { redirect } from "next/navigation";

import ROUTES from "@/lib/routes";

// Revision is a modal only. A direct visit or refresh lands on the notebook, which reopens the modal over it.
export default function RevisionPage() {
  redirect(`${ROUTES.LEARNING_SUBJECTS}?open=revision`);
}
