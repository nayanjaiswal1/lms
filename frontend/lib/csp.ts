import { TURNSTILE_ORIGIN } from "@nayanjaiswal1/kit/lib/captcha"
import { LAB_PROXY_WS_URL } from "@/lib/labs/preview-url"

const RAZORPAY_ORIGINS = "https://api.razorpay.com https://checkout.razorpay.com https://lumberjack.razorpay.com"

function buildLabFrameSources(): string[] {
  const proxyUrl = process.env.NEXT_PUBLIC_LAB_PROXY_URL
  if (!proxyUrl) return []
  const { protocol, host } = new URL(proxyUrl.replace(/^ws/, "http"))
  return [`${protocol}//${host}`, `${protocol}//*.${host}`]
}

function buildLabConnectSource(): string {
  const { protocol, host } = new URL(LAB_PROXY_WS_URL)
  return `${protocol}//${host}`
}

export function generateNonce(): string {
  return btoa(crypto.randomUUID())
}

export function buildCsp(nonce: string): string {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL
  const mediaUrl = process.env.NEXT_PUBLIC_MEDIA_URL
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic' 'wasm-unsafe-eval' ${TURNSTILE_ORIGIN}${process.env.NODE_ENV === "development" ? " 'unsafe-eval'" : ""}`,
    "style-src 'self' 'unsafe-inline'",
    ["img-src 'self' data: blob: https://avatars.githubusercontent.com https://lh3.googleusercontent.com https://graph.microsoft.com https://raw.githubusercontent.com https://user-images.githubusercontent.com https://cdn.razorpay.com", mediaUrl].filter(Boolean).join(" "),
    ["media-src 'self' blob:", mediaUrl].filter(Boolean).join(" "),
    "font-src 'self' data:",
    ["connect-src 'self'", TURNSTILE_ORIGIN, RAZORPAY_ORIGINS, apiUrl, mediaUrl, buildLabConnectSource(), ...buildLabFrameSources()].filter(Boolean).join(" "),
    "worker-src 'self' blob:",
    [`frame-src https://www.youtube-nocookie.com ${TURNSTILE_ORIGIN} ${RAZORPAY_ORIGINS}`, ...buildLabFrameSources()].join(" "),
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ")
}
