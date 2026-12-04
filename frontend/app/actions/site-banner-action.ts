"use server";

import { cookies } from "next/headers";

import { BANNER_DISMISSED_COOKIE } from "@/lib/site-status";

const THIRTY_DAYS = 60 * 60 * 24 * 30;

export async function dismissSiteBannerAction(version: string): Promise<void> {
  (await cookies()).set(BANNER_DISMISSED_COOKIE, version, {
    path: "/",
    maxAge: THIRTY_DAYS,
    sameSite: "lax",
    httpOnly: true,
    secure: process.env.NODE_ENV === "production",
  });
}
