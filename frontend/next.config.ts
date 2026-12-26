import { fileURLToPath } from "url";
import type { NextConfig } from "next";
import type { RemotePattern } from "next/dist/shared/lib/image-config";

const projectRoot = fileURLToPath(new URL(".", import.meta.url));

function buildSecurityHeaders() {
  return [
    { key: "X-DNS-Prefetch-Control", value: "on" },
    { key: "Strict-Transport-Security", value: "max-age=63072000; includeSubDomains; preload" },
    { key: "X-Frame-Options", value: "DENY" },
    { key: "X-Content-Type-Options", value: "nosniff" },
    { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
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
  output: "standalone",

  allowedDevOrigins: process.env.NEXT_ALLOWED_DEV_ORIGINS?.split(",").map((h) => h.trim()).filter(Boolean),

  turbopack: {
    root: projectRoot,
    resolveAlias: {
      "monaco-editor/esm/vs/editor/editor.api": "./lib/courses/monaco-global.js",
      "monaco-vim": "./node_modules/monaco-vim/dist/monaco-vim.umd.js",
    },
  },

  transpilePackages: ["postcss", "@nayanjaiswal1/kit"],

  async headers() {
    return [
      { source: "/(.*)", headers: buildSecurityHeaders() },
      { source: NOINDEX_SOURCE, headers: [{ key: "X-Robots-Tag", value: "noindex, nofollow" }] },
    ];
  },

  async redirects() {
    return [
      { source: "/admin/labs/platform-labs", destination: "/platform/labs", permanent: true },
      { source: "/projects", destination: "/workspaces", permanent: false },
      { source: "/projects/:path*", destination: "/workspaces", permanent: false },
      { source: "/wishlist", destination: "/courses/wishlist", permanent: true },
      { source: "/paths/public", destination: "/paths", permanent: true },
      { source: "/paths/discover", destination: "/paths", permanent: true },
      { source: "/courses/browse", destination: "/courses", permanent: true },
      { source: "/courses/v2", destination: "/courses", permanent: true },
      { source: "/paths/public/:slug", destination: "/paths/:slug", permanent: true },
      { source: "/labs", destination: "/labs/catalog", permanent: false },
      { source: "/lab", destination: "/labs/catalog", permanent: false },
      { source: "/teach/debug-labs/:path*", destination: "/teach/labs/:path*", permanent: true },
      { source: "/weekly-recap", destination: "/learning/recap", permanent: true },
      { source: "/highlights", destination: "/learning/highlights", permanent: true },
      { source: "/learning/knowledge", destination: "/learning/subjects", permanent: true },
      { source: "/learning/questions", destination: "/learning/subjects", permanent: true },
      { source: "/interview-prep/new", destination: "/learning/jd", permanent: true },
      { source: "/learning/improving", destination: "/learning/mistakes?view=improving", permanent: true },
      { source: "/learning/resolved", destination: "/learning/mistakes?view=resolved", permanent: true },
      { source: "/diary", destination: "/journal", permanent: true },
      { source: "/diary/:path*", destination: "/journal", permanent: true },
      { source: "/mistakes", destination: "/learning/revision", permanent: true },
      { source: "/review", destination: "/learning/revision", permanent: true },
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

  typescript: { ignoreBuildErrors: false },

  reactStrictMode: true,

  experimental: {
    staleTimes: { dynamic: 0, static: 30 },
    optimizePackageImports: ["framer-motion", "@tiptap/react", "cmdk"],
  },
};

export default nextConfig;
