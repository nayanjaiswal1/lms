import { Playfair_Display } from "next/font/google";

export const diarySerif = Playfair_Display({
  subsets: ["latin"],
  variable: "--font-diary-serif",
  display: "swap",
  weight: ["600", "700"],
});
