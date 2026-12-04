export type BannerSeverity = "info" | "warn" | "critical";

interface SiteBanner {
  message: string;
  severity: BannerSeverity;
  dismissible: boolean;
  ends_at: string | null;
  version: string;
}

export interface Maintenance {
  enabled: boolean;
  message: string;
}

export interface SiteStatus {
  banner: SiteBanner | null;
  maintenance: Maintenance;
}

export interface AdminBanner {
  message: string;
  severity: BannerSeverity;
  starts_at: string | null;
  ends_at: string | null;
  dismissible: boolean;
}

export interface AdminSiteStatus {
  banner: AdminBanner | null;
  maintenance: Maintenance;
}

export const BANNER_SEVERITY_OPTIONS: readonly { label: string; value: BannerSeverity }[] = [
  { label: "Info", value: "info" },
  { label: "Warning", value: "warn" },
  { label: "Critical", value: "critical" },
];

export const BANNER_MESSAGE_MAX = 500;

export const BANNER_DISMISSED_COOKIE = "site_banner_dismissed";
