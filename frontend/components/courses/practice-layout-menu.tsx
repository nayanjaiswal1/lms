import { LayoutGrid } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Switch } from "@/components/ui/switch";
import { PracticeSettingRow } from "@/components/courses/practice-setting-row";
import { cn } from "@/lib/utils";
import type { PracticeArrangement } from "@/lib/courses/use-practice-layout";

export interface PracticeLayoutMenuProps {
  arrangement: PracticeArrangement;
  descriptionHidden: boolean;
  onArrangement: (arrangement: PracticeArrangement) => void;
  onToggleDescription: () => void;
  onResetPanels: () => void;
}

const BLOCK = "rounded border border-border bg-muted";

// Each thumbnail draws the panels where the layout puts them: description, editor, console.
const LAYOUTS: readonly { value: PracticeArrangement; label: string; thumbnail: React.ReactNode }[] = [
  {
    value: "default",
    label: "Default",
    thumbnail: (
      <>
        <span className={cn(BLOCK, "flex-1")} />
        <span className="flex flex-1 flex-col gap-1">
          <span className={cn(BLOCK, "flex-[3]")} />
          <span className={cn(BLOCK, "flex-[2]")} />
        </span>
      </>
    ),
  },
  {
    value: "leet",
    label: "Leet",
    thumbnail: (
      <>
        <span className={cn(BLOCK, "flex-1")} />
        <span className={cn(BLOCK, "flex-1")} />
        <span className={cn(BLOCK, "flex-1")} />
      </>
    ),
  },
];

/** LeetCode's layout picker: a thumbnail per layout, then the panel actions. */
export function PracticeLayoutMenu({ arrangement, descriptionHidden, onArrangement, onToggleDescription, onResetPanels }: PracticeLayoutMenuProps) {
  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button aria-label="Layout" className="hidden lg:inline-flex" size="sm" title="Layout" type="button" variant="ghost">
          <LayoutGrid aria-hidden className="h-4 w-4" />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="flex w-80 flex-col gap-3">
        <h3 className="text-sm font-semibold">Layouts</h3>
        <div className="grid grid-cols-2 gap-3">
          {LAYOUTS.map((l) => (
            <Button aria-pressed={arrangement === l.value} className="group flex h-auto flex-col items-start gap-2 p-0" key={l.value} type="button" variant="unstyled"
              onClick={() => onArrangement(l.value)}
            >
              <span className={cn("relative flex h-24 w-full rounded-lg border-2 p-1", arrangement === l.value ? "border-foreground" : "border-transparent")}>
                <span aria-hidden className="flex flex-1 gap-1">{l.thumbnail}</span>
                {arrangement !== l.value && (
                  <span aria-hidden className="absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 rounded-full bg-foreground px-4 py-1 text-sm font-medium text-background opacity-0 transition-opacity duration-fast group-hover:opacity-100 group-focus-visible:opacity-100">
                    Apply
                  </span>
                )}
              </span>
              <span className={cn("px-1 text-sm", arrangement === l.value ? "font-medium text-foreground" : "text-muted-foreground")}>{l.label}</span>
            </Button>
          ))}
        </div>
        <div className="flex flex-col gap-2 border-t border-border pt-3">
          <PracticeSettingRow label="Description panel">
            <Switch aria-label="Description panel" checked={!descriptionHidden} onCheckedChange={onToggleDescription} />
          </PracticeSettingRow>
          <Button size="sm" type="button" variant="secondary" onClick={onResetPanels}>Reset panel sizes</Button>
        </div>
      </PopoverContent>
    </Popover>
  );
}
