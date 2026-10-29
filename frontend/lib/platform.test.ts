import { describe, expect, it } from "vite-plus/test";
import { isPlatformOwner, isPlatformStaff } from "@/lib/platform";

describe("platform role helpers", () => {
  it("staff = platform_admin or owner; owner = super_admin only", () => {
    expect([isPlatformStaff({ platform_role: "platform_admin" }), isPlatformOwner({ platform_role: "platform_admin" })]).toEqual([true, false]);
    expect([isPlatformStaff({ platform_role: "super_admin" }), isPlatformOwner({ platform_role: "super_admin" })]).toEqual([true, true]);
  });
  it("regular users and missing users are neither", () => {
    for (const u of [{ platform_role: "user" }, { platform_role: null }, {}, null, undefined]) {
      expect([isPlatformStaff(u), isPlatformOwner(u)]).toEqual([false, false]);
    }
  });
});
