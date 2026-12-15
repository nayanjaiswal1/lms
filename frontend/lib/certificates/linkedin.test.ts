import { describe, expect, it } from "vite-plus/test";
import { linkedInAddUrl } from "./linkedin";

describe("linkedInAddUrl", () => {
  it("sends the 1-based UTC issue month and year with the cert id and verify URL", () => {
    const url = new URL(linkedInAddUrl(
      { cert_uuid: "c-1", course_title: "Go & SQL", issued_at: "2026-01-31T23:30:00-05:00" },
      "https://x.test/certificates/c-1",
    ));
    expect(url.searchParams.get("issueYear")).toBe("2026");
    expect(url.searchParams.get("issueMonth")).toBe("2");
    expect(url.searchParams.get("name")).toBe("Go & SQL");
    expect(url.searchParams.get("certId")).toBe("c-1");
    expect(url.searchParams.get("certUrl")).toBe("https://x.test/certificates/c-1");
  });
});
