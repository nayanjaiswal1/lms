import { describe, expect, it } from "vite-plus/test";
import { dockOffset, removeDock, setDock } from "@/lib/labs/dock-stack";

const vars = new Map<string, string>();
Object.assign(globalThis, {
  document: {
    documentElement: {
      style: {
        setProperty: (k: string, v: string) => vars.set(k, v),
        removeProperty: (k: string) => vars.delete(k),
      },
    },
  },
});

describe("dock stack", () => {
  it("stacks panels on one edge in docking order and reserves their sum", () => {
    setDock("terminal", "bottom", 300);
    setDock("toc", "bottom", 200);
    setDock("ide", "right", 400);
    expect(dockOffset("terminal")).toBe(0);
    expect(dockOffset("toc")).toBe(300);
    expect(dockOffset("ide")).toBe(0);
    expect(vars.get("--lab-console-bottom")).toBe("500px");
    expect(vars.get("--lab-console-right")).toBe("400px");

    // Resizing keeps the order; closing the lower panel drops the other to the edge.
    setDock("terminal", "bottom", 44);
    expect(dockOffset("toc")).toBe(44);
    removeDock("terminal");
    expect(dockOffset("toc")).toBe(0);
    expect(vars.get("--lab-console-bottom")).toBe("200px");

    // Re-docking to the other edge moves its reservation there.
    setDock("toc", "right", 200);
    expect(vars.has("--lab-console-bottom")).toBe(false);
    expect(vars.get("--lab-console-right")).toBe("600px");
    expect(dockOffset("toc")).toBe(400);
  });
});
