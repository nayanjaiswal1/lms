import { SettingsFrame } from "@/components/settings/settings-frame";

export default function BillingLayout({ children }: { children: React.ReactNode }) {
  return <SettingsFrame>{children}</SettingsFrame>;
}
