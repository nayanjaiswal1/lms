import { LabsTabs } from "@/components/layout/labs-tabs";

export default function PlatformLabsLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <LabsTabs />
      {children}
    </>
  );
}
