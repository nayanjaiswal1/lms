/** Site-wide banner and read-only maintenance switch (backend internal/platformsettings). */

export type BannerSeverity = "info" | "warn" | "critical";

interface SiteBanner {
  message: string;
  severity: BannerSeverity;
  dismissible: boolean;
  ends_at: string | null;
  /** Changes whenever staff save the banner, so an edit shows it again to people who dismissed it. */
  version: string;
}

export interface Maintenance {
  enabled: boolean;
  message: string;
}

/** What every visitor gets: the banner only while inside its window. */
export interface SiteStatus {
  banner: SiteBanner | null;
  maintenance: Maintenance;
}

/** What the platform owner edits: the banner as saved, even when outside its window. */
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

/** Cookie holding the version of the banner this browser dismissed. */
export const BANNER_DISMISSED_COOKIE = "site_banner_dismissed";
