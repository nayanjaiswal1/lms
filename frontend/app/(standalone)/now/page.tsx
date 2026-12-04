import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Besley, Albert_Sans, Fragment_Mono } from "next/font/google";
import { TaskApp } from "@/components/tasks/task-app";
import { TaskSwitch } from "@/components/tasks/task-switch";
import { getFeatureConfig } from "@/lib/server/features";
import { FEATURES } from "@/lib/features";
import "./now.css";

const serif = Besley({ subsets: ["latin"], variable: "--font-wn-serif" });
const sans = Albert_Sans({ subsets: ["latin"], variable: "--font-wn-sans" });
const mono = Fragment_Mono({ subsets: ["latin"], weight: "400", variable: "--font-wn-mono" });

export const metadata: Metadata = { title: "What Now?" };

export default async function NowPage() {
  const { entitlements } = await getFeatureConfig();
  if (!entitlements.includes(FEATURES.WHAT_NOW)) notFound();

  return (
    <div className="relative">
      <div className={`${serif.variable} ${sans.variable} ${mono.variable} wn-root`}>
        <TaskApp />
      </div>
      <TaskSwitch />
    </div>
  );
}
