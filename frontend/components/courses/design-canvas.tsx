"use client";

import "@excalidraw/excalidraw/index.css";
import dynamic from "next/dynamic";
import { useRef } from "react";
import { useTheme } from "next-themes";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { saveDesignSceneAction } from "@/lib/design-actions";
import type { DesignScene } from "@/lib/design";

const AUTOSAVE_DEBOUNCE_MS = 1500;

const Excalidraw = dynamic(
  async () => {
    const [{ Excalidraw: Comp }, { SYSTEM_DESIGN_LIBRARY }] = await Promise.all([
      import("@excalidraw/excalidraw"),
      import("@/lib/design-library"),
    ]);
    return function BoundExcalidraw(props: React.ComponentProps<typeof Comp>) {
      const { initialData } = props;
      if (initialData === undefined || initialData === null || typeof initialData === "function") {
        return <Comp {...props} initialData={{ libraryItems: SYSTEM_DESIGN_LIBRARY }} />;
      }
      if (initialData instanceof Promise) {
        return <Comp {...props} initialData={initialData.then((data) => ({ ...data, libraryItems: SYSTEM_DESIGN_LIBRARY }))} />;
      }
      return <Comp {...props} initialData={{ ...initialData, libraryItems: SYSTEM_DESIGN_LIBRARY }} />;
    };
  },
  { ssr: false, loading: () => <Skeleton className="h-full w-full" /> },
);

interface DesignCanvasProps {
  moduleId: string;
  attemptId: string;
  initialScene: DesignScene;
}

export function DesignCanvas({ moduleId, attemptId, initialScene }: DesignCanvasProps) {
  const { resolvedTheme } = useTheme();
  const saveTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  const handleChange: React.ComponentProps<typeof Excalidraw>["onChange"] = (elements, appState, files) => {
    if (saveTimer.current) clearTimeout(saveTimer.current);
    saveTimer.current = setTimeout(() => {
      void saveDesignSceneAction(moduleId, attemptId, {
        elements,
        appState: { viewBackgroundColor: appState.viewBackgroundColor, zoom: appState.zoom, scrollX: appState.scrollX, scrollY: appState.scrollY },
        files,
      });
    }, AUTOSAVE_DEBOUNCE_MS);
  };

  return (
    <div className="h-full w-full [&_.excalidraw]:h-full">
      <Excalidraw
        initialData={{ elements: initialScene.elements, appState: initialScene.appState, scrollToContent: true }}
        theme={resolvedTheme === "dark" ? "dark" : "light"}
        onChange={handleChange}
      />
    </div>
  );
}
