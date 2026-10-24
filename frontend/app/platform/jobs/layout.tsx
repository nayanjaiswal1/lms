import { RouteTabs } from "@/components/layout/route-tabs";
import ROUTES from "@/lib/routes";

export default function JobsLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <RouteTabs
        tabs={[
          { label: "Jobs", href: ROUTES.PLATFORM_JOBS, exact: true },
          { label: "Worker health", href: ROUTES.PLATFORM_JOBS_WORKERS },
        ]}
      />
      {children}
    </>
  );
}
