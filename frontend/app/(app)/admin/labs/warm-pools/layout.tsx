import { OrgLabsTabs } from "@/components/layout/org-labs-tabs";

export default function OrgLabsLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <OrgLabsTabs />
      {children}
    </>
  );
}
