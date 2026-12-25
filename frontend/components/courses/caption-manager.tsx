"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { CAPTION_LANGUAGES } from "@/lib/constants";
import { MAX_CAPTION_BYTES, type VideoCaption } from "@/lib/courses/video";
import { deleteCaptionAction, saveCaptionAction } from "@/lib/courses/video-actions";

interface CaptionManagerProps {
  moduleId: string;
  captions: VideoCaption[];
  onChanged: () => void;
}

export function CaptionManager({ moduleId, captions, onChanged }: CaptionManagerProps) {
  const [language, setLanguage] = useState(CAPTION_LANGUAGES[0].value);
  const [pending, startTransition] = useTransition();

  function save(file: File) {
    if (file.size > MAX_CAPTION_BYTES) {
      toast.error("Captions must be 900 KB or smaller.");
      return;
    }
    startTransition(async () => {
      const label = CAPTION_LANGUAGES.find((l) => l.value === language)?.label ?? language;
      const content = new TextDecoder("utf-8").decode(await file.arrayBuffer());
      const res = await saveCaptionAction(moduleId, language, { label, content });
      if (!res.ok) {
        toast.error(res.error ?? "Could not save the captions.");
        return;
      }
      toast.success(`${label} captions saved.`);
      onChanged();
    });
  }

  function remove(caption: VideoCaption) {
    startTransition(async () => {
      const res = await deleteCaptionAction(moduleId, caption.language);
      if (!res.ok) {
        toast.error(res.error ?? "Could not remove the captions.");
        return;
      }
      onChanged();
    });
  }

  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-sm font-semibold">Captions</h3>
      {captions.length === 0 ? (
        <p className="text-sm text-muted-foreground">No captions yet.</p>
      ) : (
        <ul className="flex flex-col divide-y divide-border">
          {captions.map((c) => (
            <li className="flex items-center justify-between gap-3 py-2 text-sm" key={c.language}>
              <span className="min-w-0 truncate">{c.label} <span className="text-muted-foreground">({c.language})</span></span>
              <Button aria-label={`Remove ${c.label} captions`} disabled={pending} size="sm" variant="ghost" onClick={() => remove(c)}>Remove</Button>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-col gap-2 sm:flex-row">
        <Select disabled={pending} value={language} onValueChange={setLanguage}>
          <SelectTrigger aria-label="Caption language" className="w-full sm:w-48"><SelectValue /></SelectTrigger>
          <SelectContent>
            {CAPTION_LANGUAGES.map((l) => <SelectItem key={l.value} value={l.value}>{l.label}</SelectItem>)}
          </SelectContent>
        </Select>
        <Input
          accept=".vtt,text/vtt"
          aria-label="Caption file (WebVTT)"
          disabled={pending}
          type="file"
          onChange={(e) => {
            const file = e.target.files?.[0];
            e.target.value = "";
            if (file) save(file);
          }}
        />
      </div>
      <p className="text-xs text-muted-foreground">WebVTT (.vtt), one file per language. A new file for the same language replaces the old one.</p>
    </div>
  );
}
