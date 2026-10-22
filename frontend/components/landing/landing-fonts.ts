import localFont from "next/font/local";

export const overusedGrotesk = localFont({
  src: [
    { path: "./fonts/OverusedGrotesk-Roman-w1Ll-UQr.woff2", weight: "400", style: "normal" },
    { path: "./fonts/OverusedGrotesk-Medium-DcDrrNGw.woff2", weight: "500", style: "normal" },
    { path: "./fonts/OverusedGrotesk-SemiBold-CPwdBWEz.woff2", weight: "600", style: "normal" },
  ],
  variable: "--font-overused-grotesk",
  display: "swap",
});
