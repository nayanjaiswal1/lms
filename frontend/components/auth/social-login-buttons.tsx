"use client";

import { useState, type MouseEvent } from "react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";

interface SocialLoginButtonsProps {
  disabled?: boolean;
  // Show the 18+ declaration. Returning users never need it; the backend refuses
  // to create an account without it (`age_required`), and the login page then
  // turns this on so a new user can declare and retry.
  askAge?: boolean;
  // Fired the instant a provider link is followed, so the caller can lock
  // the rest of the form (email/password submit, the other provider button)
  // for the moment before the full-page OAuth redirect takes over — an <a>
  // has no native "disabled" behavior, so without this a second click can
  // fire before navigation unloads the page.
  onProviderSelect?: () => void;
}

 
function GithubIcon() {
  return (
    <svg
      aria-hidden
      className="h-4 w-4 shrink-0"
      fill="currentColor"
      viewBox="0 0 24 24"
      xmlns="http://www.w3.org/2000/svg"
    >
      <path d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z" />
    </svg>
  );
}

// GoogleIcon — minimal inline SVG matching Google brand guidelines.
 
function GoogleIcon() {
  return (
    <svg
      aria-hidden
      className="h-4 w-4 shrink-0"
      viewBox="0 0 24 24"
      xmlns="http://www.w3.org/2000/svg"
    >
      <path
        d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
        fill="#4285F4"
      />
      <path
        d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
        fill="#34A853"
      />
      <path
        d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l3.66-2.84z"
        fill="#FBBC05"
      />
      <path
        d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"
        fill="#EA4335"
      />
    </svg>
  );
}

export function SocialLoginButtons({ disabled, askAge, onProviderSelect }: SocialLoginButtonsProps) {
  // Same-origin /api/... hrefs ride next.config.ts's rewrites() proxy to the
  // backend — a cross-site NEXT_PUBLIC_API_URL link would drop the auth
  // cookie (SameSite=Lax). NEXT_PUBLIC_API_URL is intentionally empty in the
  // Caddy same-origin setup (see frontend/.env.local) — that is not
  // "unconfigured," so it must not gate these buttons. Whether a provider is
  // actually usable depends on whether the backend has that provider's OAuth
  // app credentials, which these two flags mirror (the client ID itself isn't
  // secret — it rides in the redirect URL — but a plain enabled/disabled flag
  // avoids keeping a duplicate copy of the ID in sync between backend/.env
  // and here).
  // Declared before the provider round trip so it is on record before an
  // account is created; existing accounts can leave it unticked.
  const [ageDeclared, setAgeDeclared] = useState(false);
  const ageQuery = ageDeclared ? "?age_declared=1" : "";
  const googleDisabled = disabled || process.env.NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED !== "true";
  const githubDisabled = disabled || process.env.NEXT_PUBLIC_GITHUB_OAUTH_ENABLED !== "true";

  // <a> ignores the "disabled" attribute and the disabled: Tailwind variant
  // (it only matches real form controls), so locking a provider link takes
  // pointer-events-none + aria-disabled + a click guard, not just a prop.
  function handleClick(providerDisabled: boolean) {
    return (e: MouseEvent) => {
      if (providerDisabled) {
        e.preventDefault();
        return;
      }
      onProviderSelect?.();
    };
  }

  return (
    <div className="form-stack">
      <div className="grid grid-cols-2 gap-3">
        <Button
          asChild
          className={cn("gap-2", googleDisabled && "pointer-events-none opacity-50")}
          variant="outline"
        >
          <a
            aria-disabled={googleDisabled}
            href={`/api/auth/google${ageQuery}`}
            tabIndex={googleDisabled ? -1 : undefined}
            onClick={handleClick(googleDisabled)}
          >
            <GoogleIcon />
            Google
          </a>
        </Button>
  
        <Button
          asChild
          className={cn("gap-2", githubDisabled && "pointer-events-none opacity-50")}
          variant="outline"
        >
          <a
            aria-disabled={githubDisabled}
            href={`/api/auth/github${ageQuery}`}
            tabIndex={githubDisabled ? -1 : undefined}
            onClick={handleClick(githubDisabled)}
          >
            <GithubIcon />
            GitHub
          </a>
        </Button>
      </div>
      {askAge && (
        <div className="flex items-start gap-2.5">
          <Checkbox
            checked={ageDeclared}
            className="mt-0.5"
            disabled={disabled}
            id="social-age-declared"
            onCheckedChange={(checked) => setAgeDeclared(checked === true)}
          />
          <Label className="text-sm font-normal leading-relaxed text-muted-foreground" htmlFor="social-age-declared">
            I confirm that I am 18 years of age or older.
          </Label>
        </div>
      )}
    </div>
  );
}
