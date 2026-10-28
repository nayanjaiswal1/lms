import type { MetadataRoute } from "next";

import { absoluteUrl, SITE_URL } from "@/lib/site";

// Machine endpoints are blocked; token links are kept out by X-Robots-Tag noindex (next.config.ts), which a crawler can only read if robots.txt lets it fetch them. The signed-in app answers crawlers
// with the login page, so it needs no rule here.
export default function robots(): MetadataRoute.Robots {
  return {
    rules: [{ userAgent: "*", allow: "/", disallow: ["/api/", "/auth/", "/oauth/", "/mcp"] }],
    sitemap: absoluteUrl("/sitemap.xml"),
    host: SITE_URL,
  };
}
