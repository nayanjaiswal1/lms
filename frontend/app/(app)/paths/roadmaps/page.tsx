import type { Metadata } from "next";
import { MyPaths } from "@/components/paths/my-paths";

export const metadata: Metadata = { title: "Paths: Roadmaps" };

export default function PathRoadmapsPage() {
  return <MyPaths kind="roadmap" />;
}
