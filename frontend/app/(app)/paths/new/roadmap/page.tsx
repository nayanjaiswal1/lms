import type { Metadata } from "next";
import { NewPath } from "@/components/paths/new-path";

export const metadata: Metadata = { title: "Build my roadmap" };

export default function NewRoadmapPage() {
  return <NewPath isRoadmap />;
}
