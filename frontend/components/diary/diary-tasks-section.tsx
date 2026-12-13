"use client";

import { useMemo, useState, useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { cn } from "@/lib/utils";
import { captureBoardTaskAction, deleteBoardTaskAction, patchBoardTaskAction, type BoardTask, type TaskKind } from "@/lib/server/tasks";

interface DiaryTasksSectionProps {
  tasks: BoardTask[];
}

export function DiaryTasksSection({ tasks }: DiaryTasksSectionProps) {
  const [items, setItems] = useState(tasks);
  const [activeTag, setActiveTag] = useState<string | null>(null);
  const [, startTransition] = useTransition();

  const allTags = useMemo(() => Array.from(new Set(items.flatMap((t) => t.tags ?? []))).sort(), [items]);
  const visible = activeTag ? items.filter((t) => (t.tags ?? []).includes(activeTag)) : items;
  const buyItems = visible.filter((t) => t.kind === "buy");
  const todoItems = visible.filter((t) => t.kind === "todo");

  function handleCheck(id: string, done: boolean) {
    setItems((prev) => prev.map((t) => (t.id === id ? { ...t, status: done ? "done" as const : "inbox" as const } : t)));
    startTransition(async () => {
      await patchBoardTaskAction(id, { status: done ? "done" : "inbox" });
    });
  }

  function handleSaveDetails(id: string, title: string, description: string) {
    setItems((prev) => prev.map((t) => (t.id === id ? { ...t, title, body: description } : t)));
    startTransition(async () => {
      await patchBoardTaskAction(id, { title, body: description });
    });
  }

  function handleDelete(id: string) {
    const previous = items;
    setItems((prev) => prev.filter((t) => t.id !== id));
    startTransition(async () => {
      const result = await deleteBoardTaskAction(id);
      if (result.ok) return;
      setItems(previous);
      toast.error(result.error ?? "Couldn't delete it. Please try again.");
    });
  }

  function handleAdd(kind: TaskKind, title: string) {
    startTransition(async () => {
      const { ok, data } = await captureBoardTaskAction(title, { kind, tags: activeTag ? [activeTag] : [] });
      if (ok && data) setItems((prev) => [...prev, data]);
    });
  }

  return (
    <div className="flex flex-col gap-6">
      {allTags.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          <Button
            aria-pressed={activeTag === null}
            className={cn("touch-target px-2.5 text-xs", activeTag === null && "bg-accent")}
            size="sm"
            type="button"
            variant="ghost"
            onClick={() => setActiveTag(null)}
          >
            All
          </Button>
          {allTags.map((tag) => (
            <Button
              aria-pressed={activeTag === tag}
              className={cn("touch-target px-2.5 text-xs", activeTag === tag && "bg-accent text-primary")}
              key={tag}
              size="sm"
              type="button"
              variant="ghost"
              onClick={() => setActiveTag(tag)}
            >
              {tag}
            </Button>
          ))}
        </div>
      )}

      <TaskSection
        items={todoItems}
        title="To-Do"
        onAdd={(title) => handleAdd("todo", title)}
        onCheck={handleCheck}
        onDelete={handleDelete}
        onSaveDetails={handleSaveDetails}
      />
      <TaskSection
        items={buyItems}
        title="Buy List"
        onAdd={(title) => handleAdd("buy", title)}
        onCheck={handleCheck}
        onDelete={handleDelete}
        onSaveDetails={handleSaveDetails}
      />
    </div>
  );
}

interface TaskSectionProps {
  title: string;
  items: BoardTask[];
  onAdd: (title: string) => void;
  onCheck: (id: string, done: boolean) => void;
  onSaveDetails: (id: string, title: string, description: string) => void;
  onDelete: (id: string) => void;
}

function TaskSection({ title, items, onAdd, onCheck, onSaveDetails, onDelete }: TaskSectionProps) {
  const [editingId, setEditingId] = useState<string | null>(null);
  const [draft, setDraft] = useState({ title: "", description: "" });
  const [titleError, setTitleError] = useState(false);

  function startEdit(task: BoardTask) {
    setTitleError(false);
    setEditingId(task.id);
    setDraft({ title: task.title, description: task.body ?? "" });
  }

  function confirmEdit() {
    const trimmedTitle = draft.title.trim();
    if (trimmedTitle === "") {
      setTitleError(true);
      return;
    }
    if (editingId) onSaveDetails(editingId, trimmedTitle, draft.description.trim());
    setEditingId(null);
  }

  return (
    <div className="border-t border-border pt-4">
      <h3 className="diary-paper-headline mb-3 text-lg font-semibold text-foreground">{title}</h3>
      <ul className="flex flex-col gap-2">
        {items.map((task) => (
          <li className="flex items-start gap-2.5" key={task.id}>
            <Checkbox
              checked={task.status === "done"}
              className="mt-0.5"
              id={`diary-task-${task.id}`}
              onCheckedChange={(checked) => onCheck(task.id, checked === true)}
            />
            {editingId === task.id ? (
              <div className="flex flex-1 flex-col gap-1.5">
                <Input
                  aria-describedby={titleError ? `diary-task-error-${task.id}` : undefined}
                  aria-invalid={titleError || undefined}
                  aria-label="Title"
                  className="text-sm"
                  ref={(el) => el?.focus()}
                  value={draft.title}
                  onChange={(e) => setDraft((d) => ({ ...d, title: e.target.value }))}
                />
                {titleError && (
                  <p className="text-xs text-destructive" id={`diary-task-error-${task.id}`} role="alert">
                    Give it a title, or use Delete to remove it.
                  </p>
                )}
                <Textarea
                  className="min-h-16 text-sm"
                  placeholder="Add a description…"
                  value={draft.description}
                  onChange={(e) => setDraft((d) => ({ ...d, description: e.target.value }))}
                />
                <div className="flex gap-2">
                  <Button size="sm" onClick={confirmEdit}>
                    Save
                  </Button>
                  <Button size="sm" variant="ghost" onClick={() => setEditingId(null)}>
                    Cancel
                  </Button>
                  <Button
                    className="ml-auto text-destructive"
                    size="sm"
                    variant="ghost"
                    onClick={() => {
                      setEditingId(null);
                      onDelete(task.id);
                    }}
                  >
                    Delete
                  </Button>
                </div>
              </div>
            ) : (
              <Button className="flex-1 text-left"
                type="button"
                variant="unstyled"
                onClick={() => startEdit(task)}
              >
                <span className={cn("block text-sm text-foreground", task.status === "done" && "text-muted-foreground line-through")}>
                  {task.title}
                </span>
                {task.body && (
                  <span className="mt-0.5 block text-xs text-muted-foreground">{task.body}</span>
                )}
              </Button>
            )}
          </li>
        ))}
        <AddTaskRow onAdd={onAdd} />
      </ul>
    </div>
  );
}

interface AddTaskRowProps {
  onAdd: (title: string) => void;
}

function AddTaskRow({ onAdd }: AddTaskRowProps) {
  const [title, setTitle] = useState("");

  function submit() {
    const trimmed = title.trim();
    if (trimmed === "") return;
    onAdd(trimmed);
    setTitle("");
  }

  return (
    <li className="flex items-center gap-2">
      <Input
        className="flex-1 text-sm"
        placeholder="Add…"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            submit();
          }
        }}
      />
      <Button size="sm" type="button" variant="ghost" onClick={submit}>
        Add
      </Button>
    </li>
  );
}
