import { PageHeader } from "@/components/shared/page-header";
import { ChangeRequestTabs } from "./change-request-tabs";

export default function ChangeRequestsLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="page-container">
      <PageHeader
        description="Organisation owners ask here before changing sign-in, domains, integrations or going live."
        title="Change requests"
      />
      <ChangeRequestTabs />
      <div className="mt-6">{children}</div>
    </div>
  );
}
