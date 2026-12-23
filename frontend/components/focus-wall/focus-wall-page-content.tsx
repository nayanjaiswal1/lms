import { FocusWallCanvas } from "@/components/focus-wall/focus-wall-canvas";
import { getMyFocusCategories, getMyFocusNotes } from "@/lib/server/focus-wall";
import { cn } from "@/lib/utils";

export async function FocusWallPageContent({ standalone = false }: { standalone?: boolean }) {
  const [notes, categories] = await Promise.all([getMyFocusNotes(), getMyFocusCategories()]);

  return (
    <div
      className={cn(
        standalone ? "h-[calc(100dvh-var(--header-height))]" : "h-dvh",
        !standalone &&
          "-mx-4 -mt-4 h-[calc(100dvh-var(--header-height)-5rem)] sm:-mx-6 sm:-my-6 sm:h-[calc(100dvh-var(--header-height))] lg:-mx-8 lg:-my-8 lg:h-dvh [[data-nav=top]_&]:lg:h-[calc(100dvh-var(--header-height))]",
      )}
    >
      <FocusWallCanvas initialCategories={categories} initialNotes={notes} />
    </div>
  );
}
