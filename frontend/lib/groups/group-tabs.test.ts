import { describe, expect, it } from "vite-plus/test";
import { groupTabs } from "@/lib/groups/group-tabs";

const perms = (...codes: string[]) => new Set(codes);

describe("groupTabs", () => {
  it("shows members and chat to an attached student without staff codes", () => {
    expect(groupTabs(perms(), ["assessments"], "member")).toEqual(["members", "homework", "grades", "chat"]);
  });

  it("assessment tabs need the assessments flag as well as the code", () => {
    const viewer = perms("assessments.view_results");
    expect(groupTabs(viewer, [], "mentor")).toEqual(["members", "homework", "grades", "chat"]);
    expect(groupTabs(viewer, ["assessments"], "mentor")).toEqual(["members", "progress", "analytics", "tests", "homework", "grades", "chat"]);
  });

  it("projects needs the GitLab flag and projects.manage", () => {
    expect(groupTabs(perms("projects.manage"), [], "manager")).not.toContain("projects");
    expect(groupTabs(perms(), ["gitlab_integration"], "manager")).not.toContain("projects");
    expect(groupTabs(perms("projects.manage"), ["gitlab_integration"], "manager")).toContain("projects");
  });

  it("chat for an unattached viewer needs the moderation code", () => {
    expect(groupTabs(perms(), [], "none")).toEqual(["members"]);
    expect(groupTabs(perms("messaging.moderate"), [], "none")).toEqual(["members", "chat"]);
  });

  it("courses and import follow their management codes", () => {
    const manager = perms("assessments.manage_batches", "groups.manage");
    expect(groupTabs(manager, ["assessments"], "manager")).toEqual(["members", "courses", "homework", "grades", "admissions", "chat", "import"]);
  });

  it("mentoring needs the session booking flag and the booking code", () => {
    expect(groupTabs(perms("mentoring.manage_session_booking"), [], "mentor")).not.toContain("mentoring");
    expect(groupTabs(perms(), ["session_booking"], "mentor")).not.toContain("mentoring");
    expect(groupTabs(perms("mentoring.manage_session_booking"), ["session_booking"], "mentor")).toContain("mentoring");
  });
});
