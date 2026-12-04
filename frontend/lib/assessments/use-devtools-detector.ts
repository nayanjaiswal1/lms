"use client";

import * as React from "react";

export function useDevToolsDetector(enabled: boolean): boolean {
  const [open, setOpen] = React.useState(false);

  React.useEffect(() => {
    if (!enabled) return;

    const THRESHOLD = 160;
    const check = () => {
      const hGap = window.outerHeight - window.innerHeight;
      const wGap = window.outerWidth - window.innerWidth;
      setOpen(hGap > THRESHOLD || wGap > THRESHOLD);
    };

    check();
    const id = window.setInterval(check, 500);
    window.addEventListener("resize", check, { passive: true });

    return () => {
      window.clearInterval(id);
      window.removeEventListener("resize", check);
    };
  }, [enabled]);

  return open;
}
