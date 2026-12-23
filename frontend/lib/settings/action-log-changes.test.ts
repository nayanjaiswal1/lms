import { describe, expect, it } from "vite-plus/test";

import { stateChanges } from "./action-log-changes";

describe("stateChanges", () => {
  it("lists only changed fields and treats Go zero times and empty values as unset", () => {
    const before = { id: "1", title: "Old", due_at: "0001-01-01T00:00:00Z", tags: [], done: false, updated_at: "2026-01-01T00:00:00Z" };
    const after = { id: "1", title: "New", due_at: "0001-01-01T00:00:00Z", tags: [], done: true, updated_at: "2026-02-01T00:00:00Z" };
    expect(stateChanges(before, after)).toEqual([
      { field: "Title", before: "Old", after: "New" },
      { field: "Done", before: "false", after: "true" },
    ]);
  });

  it("shows created fields against an empty before-state and ignores non-object states", () => {
    expect(stateChanges(undefined, { name: "Read", note: "" })).toEqual([{ field: "Name", before: "—", after: "Read" }]);
    expect(stateChanges(null, [1, 2])).toEqual([]);
  });
});
