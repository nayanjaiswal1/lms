import { Suspense } from "react";
import { Inter } from "next/font/google";
import { PlanningBottomNav } from "@/components/gitlab-planning/planning-bottom-nav";
import { PlanningSidebar } from "@/components/gitlab-planning/planning-sidebar";
import { PlanningSidebarUser } from "@/components/gitlab-planning/planning-sidebar-user";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { cn } from "@/lib/utils";
import "@/components/gitlab-planning/planning.css";

const inter = Inter({ subsets: ["latin"], variable: "--font-ae-sans" });

export default function GitLabPlanningLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className={cn(inter.variable, "ae flex min-h-[calc(100dvh-var(--header-height))]")}>
      <PlanningSidebar
        user={
          <Suspense fallback={<Skeleton className="h-10 w-full" />}>
            <PlanningSidebarUser />
          </Suspense>
        }
      />
      <div className="flex min-w-0 flex-1 flex-col pb-20 lg:pb-0">{children}</div>
      <PlanningBottomNav />
    </div>
  );
}
