import type { Metadata } from "next";
import { MyPaths } from "@/components/paths/my-paths";

export const metadata: Metadata = { title: "Paths: Lists" };

export default function PathListsPage() {
  return <MyPaths kind="list" />;
}
