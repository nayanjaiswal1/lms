"use client";

import { useActionState } from "react";
import { useRouter } from "next/navigation";
import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import ROUTES from "@/lib/routes";
import {
  addPathItemAction,
  combinePathsAction,
  createPathAction,
  subscribePathAction,
} from "@/lib/paths/actions";
import type { LearningPath, PathItem, UserPathSummary } from "@/lib/server/paths";
import { usePathBuilder } from "@/lib/paths/use-path-builder";
import { announceAddOutcome } from "@/lib/paths/add-outcome";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";
import { DurationField } from "@/components/paths/duration-field";
import { AddCustomQuestionRow } from "@/components/paths/add-custom-question-row";
import { PathPreviewTable } from "@/components/paths/path-preview-table";

interface TrackOrCombinePanelProps {
  startablePaths: LearningPath[];
  userPaths: UserPathSummary[];
  itemsByPathId: Record<string, PathItem[]>;
}

interface State {
  error?: string;
}

export function TrackOrCombinePanel({ startablePaths, userPaths, itemsByPathId }: TrackOrCombinePanelProps) {
  const router = useRouter();
  const focus = useFocusCheck();
  const trackedIds = new Set(userPaths.map((s) => s.id));
  const allPaths: LearningPath[] = [...userPaths, ...startablePaths];

  const {
    selectedPaths,
    excludedTopics,
    customItems,
    rows,
    toggleSelected,
    toggleExcluded,
    addCustomItem,
    addCustomItems,
    removeCustomItem,
  } = usePathBuilder(allPaths, itemsByPathId);

  const [state, formAction, pending] = useActionState<State | null, FormData>(async (_prev, fd) => {
    const pathIds = fd.getAll("path_ids") as string[];
    const name = (fd.get("name") as string)?.trim() ?? "";
    const addsNew = pathIds.length === 0 || pathIds.some((id) => !trackedIds.has(id));
    const newTitle = name || allPaths.find((s) => s.id === pathIds[0])?.name || "this path";
    if (addsNew && !(await focus.confirm(newTitle, "Start"))) return null;

    async function addCustomItemsTo(pathId: string): Promise<string | undefined> {
      for (const item of customItems) {
        const result = await addPathItemAction(pathId, {
          title: item.title,
          category: item.category,
          difficulty: item.difficulty,
        });
        if (!result.ok) return result.error;
        announceAddOutcome(result.data);
      }
      return undefined;
    }

    if (pathIds.length === 0) {
      if (!name) return { error: "Path name is required." };
      const description = (fd.get("description") as string)?.trim();
      const category = (fd.get("category") as string)?.trim();
      const durationDays = Number(fd.get("duration_days")) || undefined;
      const result = await createPathAction({
        name,
        description: description || undefined,
        category: category || undefined,
        duration_days: durationDays,
      });
      if (!result.ok) return { error: result.error };
      if (result.data) {
        const addError = await addCustomItemsTo(result.data.id);
        if (addError) return { error: addError };
        router.push(ROUTES.learningPath(result.data.slug));
      }
      return null;
    }

    const needsOwnedCopy = excludedTopics.length > 0 || customItems.length > 0;

    if (!needsOwnedCopy) {
      for (const id of pathIds) {
        if (trackedIds.has(id)) continue;
        const result = await subscribePathAction(id);
        if (!result.ok) return { error: result.error };
      }

      if (pathIds.length === 1) {
        const path = allPaths.find((s) => s.id === pathIds[0]);
        router.push(ROUTES.learningPath(path?.slug ?? ""));
        return null;
      }
    }

    if (!name) return { error: "Path name is required to combine multiple paths." };

    const result = await combinePathsAction({
      name,
      path_ids: pathIds,
      exclude_topic_tags: excludedTopics.length > 0 ? excludedTopics : undefined,
    });
    if (!result.ok) return { error: result.error };
    if (result.data) {
      const addError = await addCustomItemsTo(result.data.id);
      if (addError) return { error: addError };
      router.push(ROUTES.learningPath(result.data.slug));
    }
    return null;
  }, null);

  return (
    <>
      <section className="card-base p-6">
        <h2 className="section-title mb-1 text-lg">Track, combine, or create custom</h2>
        <form action={formAction} className="form-stack">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="path-name">Path name</Label>
            <Input
              disabled={pending}
              id="path-name"
              name="name"
              placeholder="My DSA Revision List"
            />
          </div>

          {allPaths.length > 0 && (
            <div className="flex flex-col gap-1.5">
              <Label>Paths</Label>
              <ul className="flex flex-col divide-y divide-border rounded-md border border-border">
                {allPaths.map((path) => (
                  <li className="flex items-center gap-3 px-3 py-2.5" key={path.id}>
                    <Checkbox
                      disabled={pending}
                      id={`path-${path.id}`}
                      name="path_ids"
                      value={path.id}
                      onCheckedChange={(checked) => toggleSelected(path.id, checked === true)}
                    />
                    <Label className="flex-1 cursor-pointer font-normal" htmlFor={`path-${path.id}`}>
                      {path.name}
                    </Label>
                    <span className="text-xs text-muted-foreground">
                      {path.item_count} question{path.item_count === 1 ? "" : "s"}
                    </span>
                  </li>
                ))}
              </ul>
              <p className="text-xs text-muted-foreground">
                Check none for a blank path, one to track it, or two or more to combine them into a new deduped
                path.
              </p>
            </div>
          )}

          <AddCustomQuestionRow onAddCustom={addCustomItem} onAddCustomBulk={addCustomItems} />

          <details>
            <summary className="cursor-pointer text-sm text-muted-foreground select-none">
              Category & description (used only when creating a blank path)
            </summary>
            <div className="form-stack mt-3">
              <div className="flex flex-col gap-1.5">
                <Label htmlFor="path-category">Category</Label>
                <Input disabled={pending} id="path-category" name="category" placeholder="DSA" />
              </div>
              <DurationField disabled={pending} id="path-duration" name="duration_days" />
              <div className="flex flex-col gap-1.5">
                <Label htmlFor="path-description">Description</Label>
                <Textarea disabled={pending} id="path-description" name="description" rows={3} />
              </div>
            </div>
          </details>

          {state?.error && <p className="text-sm text-destructive">{state.error}</p>}
          <div>
            <Button disabled={pending} type="submit">
              {pending ? "Submitting…" : "Continue"}
            </Button>
          </div>
        </form>
      </section>

      {(selectedPaths.length > 0 || customItems.length > 0) && (
        <PathPreviewTable
          excludedTopics={excludedTopics}
          rows={rows}
          onRemoveCustom={removeCustomItem}
          onToggleExclude={toggleExcluded}
        />
      )}
      <FocusCheckDialog {...focus.dialog} />
    </>
  );
}
