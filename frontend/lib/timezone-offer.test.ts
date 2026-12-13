import { describe, expect, it } from "vite-plus/test";

import { shouldOfferDeviceTimezone } from "./timezone-offer";

describe("shouldOfferDeviceTimezone", () => {
  it("offers the device zone when the saved zone is UTC", () => {
    expect(shouldOfferDeviceTimezone("UTC", "Asia/Kolkata", "")).toBe(true);
    expect(shouldOfferDeviceTimezone("Etc/UTC", "Asia/Kolkata", "")).toBe(true);
  });

  it("stays quiet when the saved zone is a real choice or the device is on UTC", () => {
    expect(shouldOfferDeviceTimezone("Europe/London", "Asia/Kolkata", "")).toBe(false);
    expect(shouldOfferDeviceTimezone("UTC", "UTC", "")).toBe(false);
    expect(shouldOfferDeviceTimezone("UTC", "", "")).toBe(false);
  });

  it("stays quiet after the user kept UTC for this device zone, and asks again for a new one", () => {
    expect(shouldOfferDeviceTimezone("UTC", "Asia/Kolkata", "Asia/Kolkata")).toBe(false);
    expect(shouldOfferDeviceTimezone("UTC", "Europe/Paris", "Asia/Kolkata")).toBe(true);
  });
});
