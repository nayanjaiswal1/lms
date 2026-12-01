import { ResizableHandle, ResizablePanel, ResizablePanelGroup } from "@/components/ui/resizable";
import { EDITOR_COLLAPSED_PX, PRACTICE_SIZES, type PracticeArrangement, type usePracticeLayout } from "@/lib/courses/use-practice-layout";

interface PracticePanelsProps {
  isDesktop: boolean;
  arrangement: PracticeArrangement;
  view: ReturnType<typeof usePracticeLayout>;
  side: React.ReactNode;
  editor: React.ReactNode;
  output: React.ReactNode;
}

// Panels sit apart on the page background, so the drag handles stay invisible until hovered.
const HANDLE = { horizontal: "w-2 bg-transparent", vertical: "h-2 bg-transparent" };

/** Description beside the editor, with the console below it or in a third column; stacked on small screens. */
export function PracticePanels({ isDesktop, arrangement, view, side, editor, output }: PracticePanelsProps) {
  const { layout, refs, onResize } = view;
  const sizes = PRACTICE_SIZES[arrangement];
  // Only the orientation changes between layouts, so the editor stays mounted and keeps its undo history.
  const work = arrangement === "leet" ? "horizontal" : "vertical";
  if (!isDesktop) {
    return (
      <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-2 pb-2">
        {!layout.sideHidden && <div className="h-96 shrink-0">{side}</div>}
        <div className="h-96 shrink-0">{editor}</div>
        <div className="h-80 shrink-0">{output}</div>
      </div>
    );
  }
  return (
    <div className="min-h-0 flex-1 px-2 pb-2">
      <ResizablePanelGroup groupRef={refs.columns} orientation="horizontal">
        <ResizablePanel collapsedSize={0} collapsible defaultSize={`${sizes.columns["practice-side"]}%`} id="practice-side" maxSize="70%" minSize="25%" panelRef={refs.side} onResize={onResize.side}>
          <div className="h-full" inert={layout.sideHidden}>{side}</div>
        </ResizablePanel>
        <ResizableHandle className={HANDLE.horizontal} orientation="horizontal" />
        <ResizablePanel defaultSize={`${sizes.columns["practice-work"]}%`} id="practice-work" minSize="30%">
          <ResizablePanelGroup groupRef={refs.rows} orientation={work}>
            <ResizablePanel collapsedSize={EDITOR_COLLAPSED_PX} collapsible={work === "vertical"} defaultSize={`${sizes.work["practice-editor"]}%`} id="practice-editor" minSize="20%" panelRef={refs.editor} onResize={onResize.editor}>
              {editor}
            </ResizablePanel>
            <ResizableHandle className={HANDLE[work]} orientation={work} />
            <ResizablePanel collapsedSize={0} collapsible defaultSize={`${sizes.work["practice-console"]}%`} id="practice-console" minSize={work === "vertical" ? "12%" : "25%"} panelRef={refs.output} onResize={onResize.output}>
              <div className="h-full" inert={layout.consoleHidden}>{output}</div>
            </ResizablePanel>
          </ResizablePanelGroup>
        </ResizablePanel>
      </ResizablePanelGroup>
    </div>
  );
}
