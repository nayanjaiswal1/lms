import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ groupId: string }>;
  searchParams: Promise<{ job?: string }>;
}

// Bulk import now runs inside a modal on the group page (see bulk-import-panel.tsx)
// instead of its own route. This shim keeps old bookmarked/shared links — including
// in-progress "?job=" links — working by forwarding them to the modal's URL state.
export default async function GroupImportRedirect({ params, searchParams }: Props) {
  const { groupId: id } = await params;
  const { job } = await searchParams;

  const query = new URLSearchParams({ "bulk-import": "true" });
  if (job) {
    query.set("job", job);
    query.set("step", "progress");
  }
  redirect(`${ROUTES.group(id)}?${query.toString()}`);
}
