import { fileURLToPath } from "url";
import type { NextConfig } from "next";
import type { RemotePattern } from "next/dist/shared/lib/image-config";

const projectRoot = fileURLToPath(new URL(".", import.meta.url));

// Content-Security-Policy is per-request (nonce) and set in proxy.ts via lib/csp.ts.
function buildSecurityHeaders() {
  return [
    // Prevent DNS prefetching leaking visited URLs
    { key: "X-DNS-Prefetch-Control", value: "on" },
    // Force HTTPS for 2 years, include subdomains
    { key: "Strict-Transport-Security", value: "max-age=63072000; includeSubDomains; preload" },
    // Block iframe embedding (clickjacking)
    { key: "X-Frame-Options", value: "DENY" },
    // Prevent MIME-type sniffing
    { key: "X-Content-Type-Options", value: "nosniff" },
    // Limit referrer info sent cross-origin
    { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
    // Disable unused browser APIs
    { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
  ];
}

const NOINDEX_SOURCE =
  "/:path(forgot-password|reset-password|verify-email|org-select|onboarding|invitations|last-visited|certificates|join|hire|calendar|auth)/:rest*";

function buildMediaRemotePattern(): RemotePattern[] {
  const mediaUrl = process.env.NEXT_PUBLIC_MEDIA_URL;
  if (!mediaUrl) return [];
  const url = new URL(mediaUrl);
  return [{
    protocol: url.protocol.replace(":", "") as "http" | "https",
    hostname: url.hostname,
    port: url.port || undefined,
    pathname: "/**",
  }];
}

const nextConfig: NextConfig = {
  // Bundles a minimal `.next/standalone` server — required by frontend/Dockerfile's
  // production runtime stage. No effect on `next dev`.
  output: "standalone",

  // Next dev blocks the HMR websocket (`/_next/webpack-hmr`) for any request
  // whose origin isn't localhost — silently breaks live-reload (page loads,
  // edits never appear) when testing from a phone or another LAN device.
  // Comma-separated hosts in NEXT_ALLOWED_DEV_ORIGINS (LAN IP, Tailscale name).
  allowedDevOrigins: process.env.NEXT_ALLOWED_DEV_ORIGINS?.split(",").map((h) => h.trim()).filter(Boolean),

  // Pins the workspace root explicitly. Without this, Turbopack's own root-inference
  // (walking up from this directory looking for a lockfile) can pick the wrong
  // ancestor when more than one lockfile is present (this repo has both
  // package-lock.json and pnpm-lock.yaml in this same directory) and then fail with
  // "Next.js package not found" because it's resolving node_modules relative to the
  // wrong root.
  turbopack: { root: projectRoot },

  // postcss (pulled in by sanitize-html) is on Next default server-external list.
  // Turbopack loads it through a hashed alias it writes while compiling, which the
  // already-running Bun dev server cannot resolve (every lesson page 500s).
  // Bundling it removes the alias.
  transpilePackages: ["postcss", "@nayanjaiswal1/kit"],

  async headers() {
    return [
      { source: "/(.*)", headers: buildSecurityHeaders() },
      // Flow steps and token links: reachable, never worth a search result.
      { source: NOINDEX_SOURCE, headers: [{ key: "X-Robots-Tag", value: "noindex, nofollow" }] },
    ];
  },

  // Legacy /projects UI was replaced by Workspaces.
  async redirects() {
    return [
      // The platform-owner labs page moved under the platform console.
      { source: "/admin/labs/platform-labs", destination: "/platform/labs", permanent: true },
      { source: "/projects", destination: "/workspaces", permanent: false },
      { source: "/projects/:path*", destination: "/workspaces", permanent: false },
      // The guest view of a public path used to live under /paths/public; shared links keep working.
      { source: "/paths/public", destination: "/paths", permanent: true },
      { source: "/paths/public/:slug", destination: "/paths/:slug", permanent: true },
      { source: "/labs", destination: "/labs/catalog", permanent: false },
      { source: "/lab", destination: "/labs/catalog", permanent: false },
      // The lab builder moved when "debug lab" and "lab" became one concept.
      { source: "/teach/debug-labs/:path*", destination: "/teach/labs/:path*", permanent: true },
      // The weekly recap became a tab of My learning; sent emails link the old address.
      { source: "/weekly-recap", destination: "/learning/recap", permanent: true },
      // Saved highlights became a tab of My learning.
      { source: "/highlights", destination: "/learning/highlights", permanent: true },
      // The learning journal became the second view of /diary.
      { source: "/journal", destination: "/diary/journal", permanent: true },
      // Mistakes became cards in the one revision queue.
      { source: "/mistakes", destination: "/learning/revision", permanent: true },
      // Revision became a tab of My learning; sent emails link the old address.
      { source: "/review", destination: "/learning/revision", permanent: true },
      // Batches, cohort groups and cohorts became one Groups area (the roster page is the group's root).
      { source: "/batches/:id/people", destination: "/groups/:id", permanent: true },
      { source: "/batches/:id/:path*", destination: "/groups/:id/:path*", permanent: true },
      { source: "/batches", destination: "/groups", permanent: true },
      { source: "/cohort-groups/:path*", destination: "/groups", permanent: true },
      { source: "/cohort-groups", destination: "/groups", permanent: true },
      { source: "/mentoring/batches", destination: "/groups", permanent: true },
      { source: "/workspaces/cohorts", destination: "/groups/projects", permanent: true },
      { source: "/workspaces/cohorts/new", destination: "/groups/projects/new", permanent: true },
    ];
  },

  // Mirrors Caddyfile.dev's routing table so backend routes also resolve
  // when Next.js is hit directly (e.g. `pnpm dev` on :3000), not just through
  // Caddy on :80. Same BACKEND_URL every server action already uses.
  async rewrites() {
    const backendUrl = process.env.BACKEND_URL ?? process.env.NEXT_PUBLIC_API_URL;
    if (!backendUrl) return [];
    return [
      { source: "/api/:path*", destination: `${backendUrl}/api/:path*` },
      { source: "/oauth/:path*", destination: `${backendUrl}/oauth/:path*` },
      { source: "/.well-known/:path*", destination: `${backendUrl}/.well-known/:path*` },
      { source: "/scim/:path*", destination: `${backendUrl}/scim/:path*` },
      { source: "/mcp", destination: `${backendUrl}/mcp` },
      { source: "/mcp/public", destination: `${backendUrl}/mcp/public` },
    ];
  },

  images: {
    remotePatterns: [
      { protocol: "https", hostname: "avatars.githubusercontent.com" },
      { protocol: "https", hostname: "lh3.googleusercontent.com" },
      { protocol: "https", hostname: "graph.microsoft.com" },
      { protocol: "https", hostname: "raw.githubusercontent.com" },
      { protocol: "https", hostname: "user-images.githubusercontent.com" },
      ...buildMediaRemotePattern(),
    ],
  },

  // Catch TypeScript errors at build time
  typescript: { ignoreBuildErrors: false },

  reactStrictMode: true,

  // Client router cache: Next 15+ defaults dynamic pages to 0s, so every
  // back/forward or revisit re-renders on the server and refetches. Keep a
  // visited page for 30s; server actions calling revalidatePath/refresh still
  // bust it immediately after a mutation.
  experimental: {
    staleTimes: { dynamic: 30, static: 180 },
    // Import only the framer-motion / tiptap pieces a page uses, not the whole package.
    optimizePackageImports: ["framer-motion", "@tiptap/react", "cmdk"],
  },
};

export default nextConfig;
