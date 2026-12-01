"use client";

import Script from "next/script";
import { useEffect, useRef, useState } from "react";

import { TURNSTILE_SCRIPT_URL } from "@/lib/captcha";

declare global {
  interface Window {
    turnstile?: {
      render: (container: HTMLElement, options: { sitekey: string }) => string | undefined;
      remove: (widgetId: string) => void;
      reset: () => void;
    };
  }
}

const SITE_KEY = process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY;

// Cloudflare Turnstile via explicit rendering: it injects a hidden
// `cf-turnstile-response` input into the enclosing <form>. Implicit rendering only
// scans when the script first loads, so a form reached by client-side navigation
// would get no widget; onReady also fires on every later mount.
// Renders nothing when no site key is configured (dev). Next.js stamps the
// request's CSP nonce on <Script>, and 'strict-dynamic' trusts what it loads.
export function TurnstileWidget() {
  const containerRef = useRef<HTMLDivElement>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!ready || !SITE_KEY || !containerRef.current) return;
    const widgetId = window.turnstile?.render(containerRef.current, { sitekey: SITE_KEY });
    return () => {
      if (widgetId) window.turnstile?.remove(widgetId);
    };
  }, [ready]);

  if (!SITE_KEY) return null;
  return (
    <>
      <Script
        src={`${TURNSTILE_SCRIPT_URL}?render=explicit`}
        strategy="afterInteractive"
        onReady={() => setReady(true)}
      />
      <div ref={containerRef} data-sitekey={SITE_KEY} />
    </>
  );
}

// Reads the solved token off the submitted form, then resets the widget:
// a Turnstile token is single-use, so every submit (even a failed one) needs
// a fresh challenge.
export function takeCaptchaToken(target: EventTarget | undefined): string {
  if (!(target instanceof HTMLFormElement)) return "";
  const token = new FormData(target).get("cf-turnstile-response");
  window.turnstile?.reset();
  return typeof token === "string" ? token : "";
}
