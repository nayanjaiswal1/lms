"use client";

import { ADD_ACCOUNT_PARAM } from "@/lib/accounts";
import type { MouseEvent } from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

interface SocialLoginButtonsProps {
  disabled?: boolean;
  ageDeclared?: boolean;
  adding?: boolean;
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

function LinkedInIcon() {
  return (
    <svg aria-hidden className="h-4 w-4 shrink-0" fill="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
      <path d="M20.447 20.452h-3.554v-5.569c0-1.328-.027-3.037-1.852-3.037-1.853 0-2.136 1.445-2.136 2.939v5.667H9.351V9h3.414v1.561h.046c.477-.9 1.637-1.85 3.37-1.85 3.601 0 4.267 2.37 4.267 5.455v6.286zM5.337 7.433c-1.144 0-2.063-.926-2.063-2.065 0-1.138.92-2.063 2.063-2.063 1.14 0 2.064.925 2.064 2.063 0 1.139-.925 2.065-2.064 2.065zm1.782 13.019H3.555V9h3.564v11.452zM22.225 0H1.771C.792 0 0 .774 0 1.729v20.542C0 23.227.792 24 1.771 24h20.451C23.2 24 24 23.227 24 22.271V1.729C24 .774 23.2 0 22.222 0h.003z" />
    </svg>
  );
}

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

export function SocialLoginButtons({ disabled, ageDeclared, adding, onProviderSelect }: SocialLoginButtonsProps) {
  const { t } = useI18n();
  const query = new URLSearchParams();
  if (ageDeclared) query.set("age_declared", "1");
  if (adding) query.set(ADD_ACCOUNT_PARAM, "1");
  const ageQuery = query.size > 0 ? `?${query}` : "";
  const locked = disabled || ageDeclared === false;
  const googleDisabled = locked || process.env.NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED !== "true";
  const githubDisabled = locked || process.env.NEXT_PUBLIC_GITHUB_OAUTH_ENABLED !== "true";
  const linkedinEnabled = process.env.NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED === "true";
  const unconfigured = [
    process.env.NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED !== "true" && "Google",
    process.env.NEXT_PUBLIC_GITHUB_OAUTH_ENABLED !== "true" && "GitHub",
  ].filter(Boolean);
  const hint =
    ageDeclared === false
      ? linkedinEnabled
        ? t("Tick the age confirmation above to sign up with Google, GitHub or LinkedIn.")
        : t("Tick the age confirmation above to sign up with Google or GitHub.")
      : unconfigured.length > 0
        ? unconfigured.length > 1
          ? t("{first} and {second} sign-in isn't available yet. Use your email instead.", { first: String(unconfigured[0]), second: String(unconfigured[1]) })
          : t("{name} sign-in isn't available yet. Use your email instead.", { name: String(unconfigured[0]) })
        : null;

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
            aria-describedby={hint ? "social-login-hint" : undefined}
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
            aria-describedby={hint ? "social-login-hint" : undefined}
            aria-disabled={githubDisabled}
            href={`/api/auth/github${ageQuery}`}
            tabIndex={githubDisabled ? -1 : undefined}
            onClick={handleClick(githubDisabled)}
          >
            <GithubIcon />
            GitHub
          </a>
        </Button>

        {linkedinEnabled && (
          <Button
            asChild
            className={cn("col-span-2 gap-2", locked && "pointer-events-none opacity-50")}
            variant="outline"
          >
            <a
              aria-describedby={hint ? "social-login-hint" : undefined}
              aria-disabled={locked}
              href={`/api/auth/linkedin${ageQuery}`}
              tabIndex={locked ? -1 : undefined}
              onClick={handleClick(Boolean(locked))}
            >
              <LinkedInIcon />
              LinkedIn
            </a>
          </Button>
        )}
      </div>
      {hint && (
        <p className="text-xs text-muted-foreground" id="social-login-hint">
          {hint}
        </p>
      )}
    </div>
  );
}
