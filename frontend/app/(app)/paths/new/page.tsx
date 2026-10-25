import type { Metadata } from "next";
import { NewPath } from "@/components/paths/new-path";

export const metadata: Metadata = { title: "Create a path" };

export default function NewPathPage() {
  return <NewPath isRoadmap={false} />;
}
