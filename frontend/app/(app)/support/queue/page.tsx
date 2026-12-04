import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

interface Props {
  searchParams: Promise<{ ticket?: string; status?: string }>;
}

export default async function Page({ searchParams }: Props) {
  const { ticket, status } = await searchParams;
  const qs = new URLSearchParams();
  if (ticket) qs.set("ticket", ticket);
  if (status) qs.set("status", status);
  redirect(`${ROUTES.SUPPORT_QUEUE}${qs.size ? `&${qs}` : ""}`);
}
