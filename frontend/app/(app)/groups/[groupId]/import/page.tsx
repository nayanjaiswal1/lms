import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ groupId: string }>;
  searchParams: Promise<{ job?: string }>;
}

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
