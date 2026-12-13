import { describe, expect, it } from "vite-plus/test";
import { isPublicViewRoute } from "@/lib/public-view";

describe("isPublicViewRoute", () => {
  it("opens the listed routes and their one-segment params", () => {
    expect(isPublicViewRoute("/paths")).toBe(true);
    expect(isPublicViewRoute("/paths/blind-75")).toBe(true);
    expect(isPublicViewRoute("/courses")).toBe(true);
    expect(isPublicViewRoute("/courses/browse")).toBe(true);
    expect(isPublicViewRoute("/courses/some-course")).toBe(true);
  });

  it("keeps signed-in-only siblings, deeper routes and other sections closed", () => {
    for (const p of ["/paths/new", "/paths/discover", "/paths/join/blind-75", "/paths/blind-75/extra", "/paths/", "/courses/new", "/courses/archived", "/courses/some-course/learn", "/pathsx"]) {
      expect(isPublicViewRoute(p), p).toBe(false);
    }
  });
});
