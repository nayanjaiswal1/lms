import { RouteTabs } from "@/components/layout/route-tabs";
import ROUTES from "@/lib/routes";

export function PrepTabs() {
  return (
    <RouteTabs
      tabs={[
        { label: "Overview", href: ROUTES.INTERVIEW_OVERVIEW },
        { label: "Question Bank", href: ROUTES.INTERVIEW_QUESTIONS },
        { label: "Weak Areas", href: ROUTES.WEAK_AREAS },
        { label: "JD Preparation", href: ROUTES.JD_PREP },
        { label: "Mock Interviews", href: ROUTES.INTERVIEW_PREP, exact: true },
      ]}
    />
  );
}
