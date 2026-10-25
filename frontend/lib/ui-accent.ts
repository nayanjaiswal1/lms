// Accent colour (Settings → Appearance): "ink" and "amber" are named in globals.css; anything else is a
// custom #rrggbb. A custom colour is adjusted per theme until it reads on that theme's surface and carries
// the button text at 4.5:1, so any pick stays usable.

export const ACCENT_HEX = /^#[0-9a-f]{6}$/;

export const isCustomAccent = (accent: string): boolean => ACCENT_HEX.test(accent);

type Rgb = [number, number, number];

function hexToRgb(hex: string): Rgb {
  const n = parseInt(hex.slice(1), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function luminance([r, g, b]: Rgb): number {
  const [lr, lg, lb] = [r, g, b].map((v) => {
    const c = v / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * lr + 0.7152 * lg + 0.0722 * lb;
}

const contrast = (a: number, b: number): number => (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);

function rgbToHsl([r, g, b]: Rgb): [number, number, number] {
  const [rn, gn, bn] = [r / 255, g / 255, b / 255];
  const max = Math.max(rn, gn, bn);
  const min = Math.min(rn, gn, bn);
  const l = (max + min) / 2;
  if (max === min) return [0, 0, l];
  const d = max - min;
  const s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
  const h = max === rn ? (gn - bn) / d + (gn < bn ? 6 : 0) : max === gn ? (bn - rn) / d + 2 : (rn - gn) / d + 4;
  return [h * 60, s, l];
}

function hslToRgb(h: number, s: number, l: number): Rgb {
  const k = (n: number) => (n + h / 30) % 12;
  const a = s * Math.min(l, 1 - l);
  const f = (n: number) => l - a * Math.max(-1, Math.min(k(n) - 3, Math.min(9 - k(n), 1)));
  return [Math.round(f(0) * 255), Math.round(f(8) * 255), Math.round(f(4) * 255)];
}

// Surfaces the accent is drawn on as text: the page backgrounds in globals.css.
const LIGHT_SURFACE = luminance([250, 250, 247]);
const DARK_SURFACE = luminance([20, 18, 17]);

/** Moves lightness one step at a time until `ok` holds; the colour keeps its hue and saturation. */
function settle(hsl: [number, number, number], step: number, ok: (l: number) => boolean): string {
  const [h, s] = hsl;
  let l = hsl[2];
  while (!ok(luminance(hslToRgb(h, s, l))) && l > 0.02 && l < 0.98) l += step;
  const [hh, ss, ll] = rgbToHsl(hslToRgb(h, s, l));
  return `${Math.round(hh)} ${Math.round(ss * 100)}% ${Math.round(ll * 100)}%`;
}

/** The `--primary` triples for light and dark mode (white button text on light, black on dark). */
export function accentTriples(hex: string): { light: string; dark: string } {
  const hsl = rgbToHsl(hexToRgb(hex));
  return {
    light: settle(hsl, -0.01, (lum) => contrast(lum, 1) >= 4.5 && contrast(lum, LIGHT_SURFACE) >= 4.5),
    dark: settle(hsl, 0.01, (lum) => contrast(lum, 0) >= 4.5 && contrast(lum, DARK_SURFACE) >= 4.5),
  };
}

/** Puts an accent on `<html>`: the attribute, and for a custom colour the two triples the stylesheet reads. */
export function setAccent(root: HTMLElement, accent: string): void {
  if (isCustomAccent(accent)) {
    const { light, dark } = accentTriples(accent);
    root.style.setProperty("--ui-accent-light", light);
    root.style.setProperty("--ui-accent-dark", dark);
    root.dataset.accent = "custom";
  } else {
    root.style.removeProperty("--ui-accent-light");
    root.style.removeProperty("--ui-accent-dark");
    root.dataset.accent = accent;
  }
}
