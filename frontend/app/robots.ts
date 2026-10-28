import type { MetadataRoute } from "next";

import { absoluteUrl, SITE_URL } from "@/lib/site";

// Token links and machine endpoints stay out of search; public pages are open. The signed-in app answers crawlers
// with the login page, so it needs no rule here.
export default function robots(): MetadataRoute.Robots {
  return {
    rules: [{ userAgent: "*", allow: "/", disallow: ["/api/", "/auth/", "/oauth/", "/mcp", "/certificates/", "/join/", "/hire/", "/calendar/invite/"] }],
    sitemap: absoluteUrl("/sitemap.xml"),
    host: SITE_URL,
  };
}
