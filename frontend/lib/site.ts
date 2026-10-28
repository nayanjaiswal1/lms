// The one place that knows the public origin and the brand copy search engines and link previews show.
// NEXT_PUBLIC_APP_URL is baked in at build time (https://<domain> for deploys).
export const SITE_URL = (process.env.NEXT_PUBLIC_APP_URL ?? "http://localhost:3002").replace(/\/+$/, "");
export const SITE_NAME = "MindForge";
export const SITE_DESCRIPTION =
  "Courses, real browser labs, coding practice and spaced-repetition revision in one place. Free plan, no card.";

export function absoluteUrl(path: string): string {
  return `${SITE_URL}${path}`;
}
