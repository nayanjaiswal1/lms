"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { Button } from "@/components/ui/button";
import ROUTES from "@/lib/routes";

const cameFromThisApp = () => document.referrer.startsWith(window.location.origin);

/**
 * Back to the previous page of this app. When the visitor arrived from outside
 * (external link, typed URL) both this button and the browser back button land
 * on home instead of leaving the platform.
 */
export function GoBackButton() {
  const router = useRouter();

  useEffect(() => {
    // Browser back is an external subscription; one guard entry keeps it inside the app.
    if (cameFromThisApp()) return;
    window.history.pushState(null, "", window.location.href);
    const toHome = () => router.replace(ROUTES.HOME);
    window.addEventListener("popstate", toHome);
    return () => window.removeEventListener("popstate", toHome);
  }, [router]);

  const goBack = () => (cameFromThisApp() ? router.back() : router.replace(ROUTES.HOME));

  return (
    <Button variant="outline" onClick={goBack}>
      <ArrowLeft aria-hidden className="h-4 w-4" />
      Go back
    </Button>
  );
}
