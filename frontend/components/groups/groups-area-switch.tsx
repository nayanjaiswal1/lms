import Link from "next/link";

import ROUTES from "@/lib/routes";

export type GroupsArea = "groups" | "projects";

// Equal-width tabs so the sliding pill (translateX(i * 100%)) lines up with the active one.
const TAB_WIDTH = { width: "6rem" } as const;

const OPTIONS: { value: GroupsArea; label: string; href: string }[] = [
  { value: "groups", label: "Groups", href: ROUTES.GROUPS },
  { value: "projects", label: "Projects", href: ROUTES.GROUP_PROJECTS },
];

interface GroupsAreaSwitchProps {
  area: GroupsArea;
  /** Whether the viewer may open Projects (GitLab flag and projects.manage). */
  showProjects: boolean;
}

// Segmented switcher between the two halves of the Groups area. Renders
// nothing when only Groups is available, since a one-option switch is noise.
export function GroupsAreaSwitch({ area, showProjects }: GroupsAreaSwitchProps) {
  if (!showProjects) return null;
  const activeIndex = Math.max(OPTIONS.findIndex((o) => o.value === area), 0);
  return (
    <nav aria-label="Groups area" className="segmented mb-4">
      <span aria-hidden className="segmented-pill" style={{ "--i": activeIndex, ...TAB_WIDTH } as React.CSSProperties} />
      {OPTIONS.map((o) => (
        <Link aria-pressed={o.value === area} className="segmented-item text-sm" href={o.href} key={o.value} replace style={TAB_WIDTH}>
          {o.label}
        </Link>
      ))}
    </nav>
  );
}
