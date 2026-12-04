"use client";

import type { Editor } from "@tiptap/react";
import { Bold, FileText, Heading2, Heading3, ImageIcon, Italic, List, ListOrdered, Quote, Redo2, TableIcon, Undo2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Separator } from "@nayanjaiswal1/kit/ui/separator";
import { uploadRevisionFileAction } from "@/lib/revision-content/actions";
import { cn } from "@/lib/utils";

interface RevisionContentToolbarProps {
  editor: Editor;
}

function ToolbarButton({ active, onClick, label, children }: { active?: boolean; onClick: () => void; label: string; children: React.ReactNode }) {
  return (
    <Button aria-label={label} className={cn("touch-target h-8 w-8 p-0", active && "bg-muted text-primary")} title={label} type="button" variant="ghost" onClick={onClick}>
      {children}
    </Button>
  );
}

export function RevisionContentToolbar({ editor }: RevisionContentToolbarProps) {
  async function upload(e: React.ChangeEvent<HTMLInputElement>, kind: "image" | "pdf") {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    const fd = new FormData();
    fd.append("file", file);
    const res = await uploadRevisionFileAction(fd);
    if (!res.ok || !res.data) {
      toast.error(res.error ?? "Upload failed.");
      return;
    }
    if (kind === "image") {
      editor.chain().focus().setImage({ src: res.data.url, alt: file.name }).run();
    } else {
      editor.chain().focus().insertContent({ type: "text", text: file.name, marks: [{ type: "link", attrs: { href: res.data.url } }] }).run();
    }
  }

  return (
    <div className="flex flex-wrap items-center gap-0.5 border-b border-border p-2">
      <ToolbarButton active={editor.isActive("bold")} label="Bold" onClick={() => editor.chain().focus().toggleBold().run()}>
        <Bold aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <ToolbarButton active={editor.isActive("italic")} label="Italic" onClick={() => editor.chain().focus().toggleItalic().run()}>
        <Italic aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <Separator className="mx-1 h-6" orientation="vertical" />
      <ToolbarButton active={editor.isActive("heading", { level: 2 })} label="Heading" onClick={() => editor.chain().focus().toggleHeading({ level: 2 }).run()}>
        <Heading2 aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <ToolbarButton active={editor.isActive("heading", { level: 3 })} label="Subheading" onClick={() => editor.chain().focus().toggleHeading({ level: 3 }).run()}>
        <Heading3 aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <ToolbarButton active={editor.isActive("bulletList")} label="Bullet list" onClick={() => editor.chain().focus().toggleBulletList().run()}>
        <List aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <ToolbarButton active={editor.isActive("orderedList")} label="Numbered list" onClick={() => editor.chain().focus().toggleOrderedList().run()}>
        <ListOrdered aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <ToolbarButton active={editor.isActive("blockquote")} label="Quote" onClick={() => editor.chain().focus().toggleBlockquote().run()}>
        <Quote aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <ToolbarButton active={editor.isActive("codeBlock")} label="Code block" onClick={() => editor.chain().focus().toggleCodeBlock().run()}>
        <span aria-hidden className="font-mono text-xs">{"{ }"}</span>
      </ToolbarButton>
      <Separator className="mx-1 h-6" orientation="vertical" />
      <ToolbarButton label="Insert table" onClick={() => editor.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()}>
        <TableIcon aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <label className="touch-target flex h-8 w-8 cursor-pointer items-center justify-center rounded-md text-foreground hover:bg-muted" title="Insert image">
        <ImageIcon aria-hidden className="h-4 w-4" />
        <span className="sr-only">Insert image</span>
        <input accept="image/jpeg,image/png,image/webp" className="sr-only" type="file" onChange={(e) => void upload(e, "image")} />
      </label>
      <label className="touch-target flex h-8 w-8 cursor-pointer items-center justify-center rounded-md text-foreground hover:bg-muted" title="Attach PDF">
        <FileText aria-hidden className="h-4 w-4" />
        <span className="sr-only">Attach PDF</span>
        <input accept="application/pdf" className="sr-only" type="file" onChange={(e) => void upload(e, "pdf")} />
      </label>
      <Separator className="mx-1 h-6" orientation="vertical" />
      <ToolbarButton label="Undo" onClick={() => editor.chain().focus().undo().run()}>
        <Undo2 aria-hidden className="h-4 w-4" />
      </ToolbarButton>
      <ToolbarButton label="Redo" onClick={() => editor.chain().focus().redo().run()}>
        <Redo2 aria-hidden className="h-4 w-4" />
      </ToolbarButton>
    </div>
  );
}
