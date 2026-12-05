import type { Metadata } from "next";

import { DuplicateInbox } from "@/components/review/duplicate-inbox";
import { getDuplicates } from "@/lib/server/dedupe";

export const metadata: Metadata = { title: "Duplicates" };

export default async function DuplicatesPage() {
  const page = await getDuplicates();
  return <DuplicateInbox initial={page} />;
}
