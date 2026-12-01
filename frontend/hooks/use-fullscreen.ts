"use client";

import { useEffect, useState, type RefObject } from "react";

// Isolated so callers never need a useEffect or another useState — the Fullscreen API's fullscreenchange event (fired on Esc, F11,
// etc.) has no server-component/use()/URL-state equivalent, so a small
// subscribing hook is the escape hatch for this one browser-only concern.
/** Full screen for `ref`'s element, or for the whole page when no ref is given. */
export function useFullscreen(ref?: RefObject<HTMLElement | null>) {
  const [isFullscreen, setIsFullscreen] = useState(false);

  useEffect(() => {
    function handleChange() {
      setIsFullscreen(document.fullscreenElement === (ref ? ref.current : document.documentElement));
    }
    document.addEventListener("fullscreenchange", handleChange);
    return () => document.removeEventListener("fullscreenchange", handleChange);
  }, [ref]);

  function toggle() {
    const target = ref ? ref.current : document.documentElement;
    const request = document.fullscreenElement ? document.exitFullscreen() : target?.requestFullscreen?.();
    // Refused or unsupported (some phones): the page simply stays as it is.
    void request?.catch(() => undefined);
  }

  return { isFullscreen, toggle };
}
