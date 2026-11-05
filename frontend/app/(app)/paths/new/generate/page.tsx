import type { Metadata } from "next";
import { NewPath } from "@/components/paths/new-path";

export const metadata: Metadata = { title: "Generate a path" };

export default function GeneratePathPage() {
  return <NewPath generate />;
}
