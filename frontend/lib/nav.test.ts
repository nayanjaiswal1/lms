import { describe, expect, it } from "vite-plus/test";
import { visibleOrgSettingsNav, ORG_SETTINGS_ACCESS } from "@/lib/org-settings-nav";
import { ALL_NAV_ITEMS, searchablePages, withPlatformGroups, LEARN_HUB_GROUPS, MAIN_NAV_GROUPS, TEACHING_HUB_GROUPS, TUTOR_NAV_GROUPS, filterNavGroups, type NavGroup } from "@/lib/nav";
import { resolveTerminology, type Terminology } from "@/lib/terminology";
import { buildNavStrip, primaryNavItems } from "@/lib/nav-strip";
import { platformGroupsFor } from "@/lib/platform-nav";
import { FEATURES, type Feature } from "@/lib/features";

const ROLES = {
  viewer: [
    "courses.view",
  ],
  member: [
    "assessments.take",
    "assessments.view_assigned",
    "content.captures",
    "content.certificates",
    "content.entries",
    "content.interview_exp",
    "content.paths",
    "content.srs",
    "content.system_design",
    "content.wiki",
    "courses.enroll",
    "courses.view",
    "mentoring.chat",
    "practice.use",
    "projects.view",
  ],
  instructor: [
    "admin.view_members",
    "assessments.create",
    "assessments.delete",
    "assessments.edit",
    "assessments.manage_batches",
    "assessments.manage_questions",
    "assessments.publish",
    "assessments.take",
    "assessments.view_assigned",
    "assessments.view_results",
    "content.captures",
    "content.certificates",
    "content.entries",
    "content.interview_exp",
    "content.paths",
    "content.srs",
    "content.system_design",
    "content.wiki",
    "contests.manage",
    "courses.create",
    "courses.delete",
    "courses.edit",
    "courses.enroll",
    "courses.publish",
    "courses.view",
    "courses.view_analytics",
    "groups.manage",
    "integrity.review",
    "labauthor.compose",
    "labauthor.manage_blocks",
    "labs.attach",
    "mentoring.assign_tickets",
    "mentoring.chat",
    "mentoring.manage_session_booking",
    "mentoring.verify_mentors",
    "mentoring.view_tickets",
    "messaging.moderate",
    "practice.use",
    "projects.create",
    "projects.manage",
    "projects.view",
    "wiki.create_spaces",
    "wiki.manage_spaces",
  ],
  mentor: [
    "admin.view_members",
    "assessments.take",
    "assessments.view_assigned",
    "assessments.view_results",
    "content.captures",
    "content.certificates",
    "content.entries",
    "content.interview_exp",
    "content.paths",
    "content.srs",
    "content.system_design",
    "content.wiki",
    "courses.enroll",
    "courses.view",
    "labs.attach",
    "mentoring.chat",
    "mentoring.claim_tickets",
    "mentoring.manage_batches",
    "mentoring.view_students",
    "mentoring.view_tickets",
    "messaging.moderate",
    "practice.use",
    "projects.create",
    "projects.view",
    "wiki.manage_spaces",
  ],
  tenant_admin: [
    "admin.manage_assignments",
    "admin.manage_members",
    "admin.manage_org",
    "admin.manage_permissions",
    "admin.manage_roles",
    "admin.view_audit_log",
    "admin.view_members",
    "admin.view_reports",
    "assessments.create",
    "assessments.delete",
    "assessments.edit",
    "assessments.manage_batches",
    "assessments.manage_questions",
    "assessments.publish",
    "assessments.take",
    "assessments.view_assigned",
    "assessments.view_results",
    "calendar.events.manage",
    "content.approve",
    "content.import",
    "content.moderate",
    "content.read",
    "content.system_design",
    "content.wiki",
    "contests.manage",
    "courses.create",
    "courses.delete",
    "courses.edit",
    "courses.enroll",
    "courses.publish",
    "courses.view",
    "courses.view_analytics",
    "groups.manage",
    "integrity.review",
    "labauthor.compose",
    "labauthor.manage_blocks",
    "labs.attach",
    "mentoring.assign_tickets",
    "mentoring.chat",
    "mentoring.manage_batches",
    "mentoring.manage_reports",
    "mentoring.manage_session_booking",
    "mentoring.verify_mentors",
    "mentoring.view_students",
    "mentoring.view_tickets",
    "messaging.moderate",
    "payments.manage_coupons",
    "payments.manage_refunds",
    "payments.manage_regional_pricing",
    "projects.create",
    "projects.manage",
    "projects.oversee",
    "projects.view",
    "support.manage",
    "wiki.create_spaces",
    "wiki.manage_spaces",
  ],
  org_owner: [
    "admin.manage_security",
  ],
  support_agent: [
    "support.manage",
  ],
} as const;

type Role = keyof typeof ROLES;

const sidebar = (role: Role, t: Terminology = resolveTerminology(null)) =>
  filterNavGroups(MAIN_NAV_GROUPS, new Set(ROLES[role]), t);
const labels = (groups: NavGroup[]) => groups.flatMap((g) => g.items.map((i) => i.label));
const hub = (role: Role, groups: NavGroup[]) =>
  labels(filterNavGroups(groups, new Set(ROLES[role]), resolveTerminology(null)));

describe("sidebar per role", () => {
  it("viewer: dashboard, help, Learn hub (courses only); no learner tools", () => {
    const l = labels(sidebar("viewer"));
    expect(l).toEqual(["Dashboard", "Learn"]);
    expect(hub("viewer", LEARN_HUB_GROUPS)).toEqual(["Courses"]);
  });

  it("member: learner surfaces, no Mentors and no teaching", () => {
    expect(labels(sidebar("member"))).toEqual(["Dashboard", "Calendar", "Learn", "Paths"]);
    const l = hub("member", LEARN_HUB_GROUPS);
    expect(l).toEqual(expect.arrayContaining(["Paths", "My learning", "Workspaces"]));
    // Revision, Notebook, Highlights and the journal are tabs and views of My learning, not menu items.
    expect(l).not.toEqual(expect.arrayContaining(["Revision"]));
    expect(l).not.toContain("Saved highlights");
    expect(l).not.toContain("Journal");
  });

  it("instructor: Instructor hub + Groups, no Mentors directory, ticket inbox in sidebar", () => {
    const l = labels(sidebar("instructor"));
    expect(l).toEqual(expect.arrayContaining(["Instructor", "Groups", "Learn"]));
    expect(l).not.toContain("Mentors");
    expect(l).not.toContain("Overview");
    expect(l).not.toContain("Roles & permissions");
    expect(hub("instructor", TEACHING_HUB_GROUPS)).toEqual(
      expect.arrayContaining(["Library", "Labs", "Question bank"]),
    );
  });

  it("mentor: Groups item, no Mentors directory, no Instructor hub", () => {
    const l = labels(sidebar("mentor"));
    expect(l).toEqual(expect.arrayContaining(["Groups", "Tickets", "Calendar"]));
    expect(l).not.toContain("Mentors");
    expect(l).not.toContain("Instructor");
  });

  it("tenant_admin: admin + support surfaces, no Mentors directory, no learner tools", () => {
    const l = labels(sidebar("tenant_admin"));
    expect(l).toEqual(
      expect.arrayContaining([
        "Calendar", "Instructor", "Groups", "Tickets",
        "Roles & permissions", "Users", "Coupons", "Content reports", "Organization settings",
      ]),
    );
    expect(l).not.toContain("Mentors");
    const learn = hub("tenant_admin", LEARN_HUB_GROUPS);
    for (const tool of ["Revision", "Journal", "Captures", "Saved highlights", "Algorithm visualizer", "Paths", "Interview experiences"]) {
      expect(learn).not.toContain(tool);
    }
  });

  it("support_agent: Support Queue only, Learn hub hidden", () => {
    expect(labels(sidebar("support_agent"))).toEqual(["Dashboard", "Tickets"]);
  });

  it("viewer (courses.view only) sees none of the newly gated items", () => {
    const l = labels(sidebar("viewer"));
    for (const hidden of ["Labs", "Workspaces", "Mentors", "Calendar"]) expect(l).not.toContain(hidden);
  });
});

describe("filterNavGroups", () => {
  it("lists a feature item only when its page opens or can be unlocked", () => {
    const { notebook } = ALL_NAV_ITEMS;
    const feature = FEATURES.KNOWLEDGE_MEMORY;
    const listed = (org: boolean, entitled: boolean, unlockable: boolean) =>
      filterNavGroups([{ items: [notebook] }], new Set(ROLES.member), resolveTerminology(null), {
        orgFeatures: new Set(org ? [feature] : []),
        entitlements: new Set(entitled ? [feature] : []),
        lockedInfo: unlockable ? { [feature]: { reason: "r", cta_label: "c", unlock_via: "plan" } } : {},
      }).length > 0;
    expect(listed(false, false, false)).toBe(false);
    expect(listed(true, false, false)).toBe(false);
    expect(listed(true, false, true)).toBe(true);
    expect(listed(true, true, false)).toBe(true);
  });

  it("lists Interview Experiences on its own only when the Interview hub is not listed", () => {
    const { interview_prep, interview_exp } = ALL_NAV_ITEMS;
    const listed = (practice: boolean, ai = practice) => {
      const on = new Set<Feature>([
        FEATURES.INTERVIEW_EXP,
        ...(practice ? [FEATURES.INTERVIEW_PREP] : []),
        ...(ai ? [FEATURES.PRACTICE_AI] : []),
      ]);
      const groups = [{ items: [interview_prep, interview_exp] }];
      const flags = { orgFeatures: on, entitlements: on, lockedInfo: {} };
      return filterNavGroups(groups, new Set(ROLES.member), resolveTerminology(null), flags).flatMap((g) =>
        g.items.map((i) => i.label),
      );
    };
    expect(listed(true)).toEqual([interview_prep.label]);
    expect(listed(false)).toEqual([interview_exp.label]);
    expect(listed(true, false)).toEqual([interview_exp.label]);
  });

  it("hideForPermission accepts an array (hide if ANY held)", () => {
    const items = [{ ...ALL_NAV_ITEMS.dashboard, label: "X", hideForPermission: ["a", "b"] }];
    expect(filterNavGroups([{ items }], new Set(["b"]), resolveTerminology(null)))
      .toEqual([]);
    expect(filterNavGroups([{ items }], new Set(["c"]), resolveTerminology(null)))
      .toHaveLength(1);
  });

  it("applies org terminology to Groups", () => {
    const school = resolveTerminology("school");
    expect(labels(sidebar("instructor", school))).toContain(school.classPlural);
    expect(school.classPlural).not.toBe("Groups");
  });

  it("bootcamp shows one Cohorts entry, never two", () => {
    const bootcamp = resolveTerminology("bootcamp");
    expect(labels(sidebar("tenant_admin", bootcamp)).filter((x) => x === "Cohorts")).toHaveLength(1);
  });
});

describe("no duplicate hrefs within a surface", () => {
  const surfaces = { sidebar: MAIN_NAV_GROUPS, learn: LEARN_HUB_GROUPS, teach: TEACHING_HUB_GROUPS };
  for (const [name, groups] of Object.entries(surfaces)) {
    it(name, () => {
      const hrefs = groups.flatMap((g) => g.items.filter((i) => !i.hideForPermission).map((i) => i.href));
      expect(hrefs.filter((h, i) => hrefs.indexOf(h) !== i)).toEqual([]);
    });
  }
  it("every ungated item is explicitly public", () => {
    const unexplained = Object.entries(ALL_NAV_ITEMS)
      .filter(([, i]) => !i.requiredPermission && !i.hub && !i.publicReason)
      .map(([k]) => k);
    expect(unexplained).toEqual([]);
  });
});

describe("private teacher menu", () => {
  const menu = (role: Role) => filterNavGroups(TUTOR_NAV_GROUPS, new Set(ROLES[role]), resolveTerminology("tutor")).flatMap((g) => g.items.map((i) => i.label));

  it("a student sees only their classes and homework", () => {
    expect(menu("member")).toEqual(["My classes", "Homework"]);
  });

  it("the teacher sees students and setup, not the student page", () => {
    expect(menu("tenant_admin")).toEqual(["Students", "Homework", "Classes", "My times", "Rates and booking", "Organization settings"]);
  });
});

describe("org settings nav", () => {
  const visible = (role: Role) => visibleOrgSettingsNav(new Set(ROLES[role])).map((i) => i.label);

  it("tenant_admin does not see the owner-only security entries", () => {
    expect(visible("tenant_admin")).toEqual(["Overview", "Members", "Invites", "Revenue", "Labs", "Usage", "Content approval", "Audit Log", "Jobs"]);
  });

  it("an owner (tenant_admin + org_owner) sees every entry", () => {
    const owner = new Set<string>([...ROLES.tenant_admin, ...ROLES.org_owner]);
    expect(visibleOrgSettingsNav(owner).map((i) => i.label)).toEqual([
      "Overview", "Members", "Invites", "Domains", "Authentication", "Integrations", "Webhooks", "Revenue", "Data & retention", "Labs", "Usage", "Content approval", "Audit Log", "Jobs",
    ]);
  });

  it("mentor, member and instructor see nothing and fail the layout guard", () => {
    for (const role of ["mentor", "member", "instructor"] as const) {
      expect(visible(role)).toEqual([]);
      expect(ORG_SETTINGS_ACCESS.some((c) => (ROLES[role] as readonly string[]).includes(c))).toBe(false);
    }
  });

  it("audit-only holder sees only Audit Log", () => {
    expect(visibleOrgSettingsNav(new Set(["admin.view_audit_log"])).map((i) => i.label)).toEqual(["Audit Log"]);
  });
});

describe("withPlatformGroups", () => {
  const base = sidebar("tenant_admin");
  const platformLabels = (role: string) =>
    withPlatformGroups(base, { platform_role: role }).slice(base.length).flatMap((g) => g.items.map((i) => i.label));

  it("the Platform owner gets every platform item, grouped", () => {
    const out = withPlatformGroups(base, { platform_role: "super_admin" });
    expect(out.slice(base.length).map((g) => g.label)).toEqual([
      "Platform", "People", "Orgs", "Content", "Commerce", "Labs", "Jobs & ops", "Features",
    ]);
    expect(platformLabels("super_admin")).toEqual(expect.arrayContaining(["Overview", "Jobs", "Users", "Change requests"]));
  });
  it("platform staff get the groups without owner-only items", () => {
    const labels = platformLabels("platform_admin");
    expect(labels).toContain("Overview");
    expect(labels).toContain("Change requests");
    expect(labels).not.toContain("Jobs");
    expect(labels).not.toContain("Audit log");
    const staffGroups = withPlatformGroups(base, { platform_role: "platform_admin" }).slice(base.length);
    expect(staffGroups.map((g) => g.label)).not.toContain("Jobs & ops");
    const labs = staffGroups.flatMap((g) => g.items).find((i) => i.label === "Labs");
    expect(labs?.href).toBe("/platform/lab-economics");
  });
  it("other users and anonymous get the groups unchanged", () => {
    for (const u of [{ platform_role: null }, { platform_role: "user" }, {}, null, undefined]) {
      expect(withPlatformGroups(base, u)).toBe(base);
    }
  });
});

describe("top nav strip", () => {
  const strip = (role: Role | null, platformRole?: string) => {
    const perms = new Set<string>(role ? ROLES[role] : []);
    const t = resolveTerminology(null);
    return buildNavStrip({
      main: filterNavGroups(MAIN_NAV_GROUPS, perms, t),
      learn: filterNavGroups(LEARN_HUB_GROUPS, perms, t),
      platform: platformRole ? platformGroupsFor({ platform_role: platformRole }) : [],
    });
  };
  const entries = (s: ReturnType<typeof strip>) => [...s.pinned.map((i) => i.label), ...s.menus.map((m) => m.label), ...s.links.map((i) => i.label)];

  it("a learner gets Dashboard and the Learn menu; Courses and Paths live in it, not beside it", () => {
    const s = strip("member");
    expect(entries(s)).toEqual(["Dashboard", "Learn"]);
    expect(s.learn?.sections.flatMap((g) => g.items.map((i) => i.label))).toEqual(expect.arrayContaining(["Courses", "Paths"]));
  });

  it("platform staff keep the learner entries and get one Platform menu on top", () => {
    const out = entries(strip("member", "platform_admin"));
    expect(out.slice(0, 2)).toEqual(["Dashboard", "Learn"]);
    expect(out.filter((l) => l === "Platform")).toHaveLength(1);
    expect(out).not.toContain("People");
  });

  it("staff without an org role still get Dashboard beside the Platform menu", () => {
    expect(entries(strip(null, "super_admin"))).toEqual(["Dashboard", "Platform"]);
  });

  it("the mobile bar leads with the learner destinations", () => {
    const t = resolveTerminology(null);
    const perms = new Set<string>(ROLES.member);
    const items = primaryNavItems(filterNavGroups(MAIN_NAV_GROUPS, perms, t), filterNavGroups(LEARN_HUB_GROUPS, perms, t));
    expect(items.slice(0, 4).map((i) => i.label)).toEqual(["Dashboard", "Courses", "Paths", "Learn"]);
  });
});

describe("searchablePages", () => {
  const pages = (role: Role | null, platformRole?: string) => {
    const perms = new Set<string>(role ? ROLES[role] : []);
    const visible = filterNavGroups([MAIN_NAV_GROUPS, LEARN_HUB_GROUPS, TEACHING_HUB_GROUPS].flat(), perms, resolveTerminology(null)).flatMap((g) => g.items);
    return searchablePages(visible, perms, platformRole ? { platform_role: platformRole } : null).map((i) => i.label);
  };

  it("covers account settings and help next to the learner pages", () => {
    expect(pages("member")).toEqual(expect.arrayContaining(["Courses", "Paths", "Preferences", "Security", "Help & support"]));
  });

  it("adds organization settings only with their permission, and platform pages only for staff", () => {
    expect(pages("member")).not.toContain("Usage");
    expect(pages("tenant_admin")).toContain("Usage");
    expect(pages(null, "platform_admin")).toEqual(expect.arrayContaining(["Change requests", "Pricing", "Preferences"]));
    expect(pages(null, "platform_admin")).not.toContain("Jobs");
  });
});
