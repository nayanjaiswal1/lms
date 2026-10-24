import { LabsTabs } from "@/components/layout/labs-tabs";

export default function LabEconomicsLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <LabsTabs />
      {children}
    </>
  );
}
