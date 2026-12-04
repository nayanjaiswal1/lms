"use client";

import Script from "next/script";
import { useEffect, useRef, useState } from "react";

import { TURNSTILE_SCRIPT_URL } from "@nayanjaiswal1/kit/lib/captcha";

declare global {
  interface Window {
    turnstile?: {
      render: (container: HTMLElement, options: { sitekey: string }) => string | undefined;
      remove: (widgetId: string) => void;
      reset: () => void;
    };
  }
}

export function TurnstileWidget({ siteKey }: { siteKey: string }) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!ready || !siteKey || !containerRef.current) return;
    const widgetId = window.turnstile?.render(containerRef.current, { sitekey: siteKey });
    return () => {
      if (widgetId) window.turnstile?.remove(widgetId);
    };
  }, [ready, siteKey]);

  if (!siteKey) return null;
  return (
    <>
      <Script
        src={`${TURNSTILE_SCRIPT_URL}?render=explicit`}
        strategy="afterInteractive"
        onReady={() => setReady(true)}
      />
      <div ref={containerRef} data-sitekey={siteKey} />
    </>
  );
}

export function takeCaptchaToken(target: EventTarget | undefined): string {
  if (!(target instanceof HTMLFormElement)) return "";
  const token = new FormData(target).get("cf-turnstile-response");
  window.turnstile?.reset();
  return typeof token === "string" ? token : "";
}
