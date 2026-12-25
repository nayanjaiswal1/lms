"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  BarChart3,
  BookOpen,
  CalendarClock,
  ClipboardCheck,
  ClipboardList,
  FolderGit2,
  GraduationCap,
  LineChart,
  MessageSquare,
  Upload,
  UserPlus,
  Users,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";
import type { GroupTabKey } from "@/lib/groups/group-tabs";

interface Props {
  groupId: string;
  tabs: GroupTabKey[];
  testsLabel: string;
}

const TAB_ICONS: Record<GroupTabKey, LucideIcon> = {
  members: Users,
  courses: BookOpen,
  progress: BarChart3,
  analytics: LineChart,
  tests: ClipboardList,
  homework: ClipboardCheck,
  grades: GraduationCap,
  admissions: UserPlus,
  chat: MessageSquare,
  mentoring: CalendarClock,
  import: Upload,
  projects: FolderGit2,
};

const TAB_LABELS: Record<GroupTabKey, string> = {
  members: "Members",
  courses: "Courses",
  progress: "Progress",
  analytics: "Analytics",
  tests: "Tests",
  homework: "Homework",
  grades: "Grades",
  admissions: "Admissions",
  chat: "Chat",
  mentoring: "Mentoring",
  import: "Import",
  projects: "Projects",
};

export function GroupTabs({ groupId, tabs, testsLabel }: Props) {
  const pathname = usePathname();

  return (
    <nav aria-label="Group sections" className="mb-6 flex gap-1 border-b border-border overflow-x-auto">
      {tabs.map((key) => {
        const href = ROUTES.groupTab(groupId, key);
        const isActive = key === "members" ? pathname === href : pathname.startsWith(href);
        const Icon = TAB_ICONS[key];
        return (
          <Link
            aria-current={isActive ? "page" : undefined}
            className={cn(
              "flex items-center gap-1.5 border-b-2 px-4 py-2.5 text-sm font-medium transition-colors duration-fast whitespace-nowrap",
              isActive
                ? "border-primary text-primary"
                : "border-transparent text-muted-foreground hover:text-foreground",
            )}
            href={href}
            key={key}
          >
            <Icon aria-hidden className="h-4 w-4" />
            {key === "tests" ? testsLabel : TAB_LABELS[key]}
          </Link>
        );
      })}
    </nav>
  );
}
