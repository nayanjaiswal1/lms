"use client";

import * as React from "react";
import Link from "next/link";
import { Sparkles } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
  DialogTrigger,
} from "@nayanjaiswal1/kit/ui/dialog";
import { apiFetch } from "@/lib/client/api";
import { WHATS_NEW_ICON_MAP, type WhatsNewEntry } from "@/lib/whats-new";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

const SEEN_KEY = "mf-whats-new-seen";

interface ListState {
  status: "idle" | "loading" | "loaded";
  entries: WhatsNewEntry[];
}
let sharedList: ListState = { status: "idle", entries: [] };
const listeners = new Set<() => void>();

function notifyListeners() {
  listeners.forEach((l) => l());
}

async function loadEntries() {
  if (sharedList.status !== "idle") return;
  sharedList = { ...sharedList, status: "loading" };
  const res = await apiFetch<{ entries: WhatsNewEntry[] }>("/whats-new");
  sharedList = { status: "loaded", entries: res?.entries ?? [] };
  notifyListeners();
}

function subscribeList(listener: () => void): () => void {
  listeners.add(listener);
  void loadEntries();
  return () => listeners.delete(listener);
}

function getListSnapshot(): ListState {
  return sharedList;
}

function formatDate(iso: string, locale: string | undefined): string {
  return new Date(iso).toLocaleDateString(locale, { day: "numeric", month: "long", year: "numeric" });
}

export function WhatsNewDialog() {
  const { t, intlLocale } = useI18n();
  const list = React.useSyncExternalStore(subscribeList, getListSnapshot, () => sharedList);
  const [selectedId, setSelectedId] = React.useState<string>();
  const latestId = list.entries[0]?.id;
  const hasUnseen = latestId !== undefined && localStorage.getItem(SEEN_KEY) !== latestId;

  function handleOpenChange(open: boolean) {
    if (!open || !latestId) return;
    localStorage.setItem(SEEN_KEY, latestId);
  }

  if (list.status === "loaded" && list.entries.length === 0) return null;
  const selected = list.entries.find((e) => e.id === selectedId) ?? list.entries[0];
  const SelectedIcon = selected ? (WHATS_NEW_ICON_MAP[selected.icon] ?? Sparkles) : Sparkles;

  return (
    <Dialog onOpenChange={handleOpenChange}>
      <DialogTrigger asChild>
        <Button aria-label={t("What's new")} className="relative touch-target" size="icon" variant="ghost">
          <Sparkles aria-hidden className="h-4 w-4" />
          {hasUnseen && <span className="absolute end-1 top-1 z-raised h-2 w-2 rounded-full bg-primary" />}
        </Button>
      </DialogTrigger>
      {selected && (
        <DialogContent className="modal-responsive gap-0 overflow-hidden p-0 sm:max-w-2xl">
          <DialogTitle className="sr-only">{t("What's new")}</DialogTitle>
          <DialogDescription className="sr-only">{t("Recent MindForge feature releases")}</DialogDescription>
          <div className="flex h-full flex-col sm:max-h-[85dvh] sm:flex-row">
            <div className="shrink-0 border-b border-border sm:w-52 sm:border-b-0 sm:border-e">
              <div className="p-4 pb-3">
                <p className="text-sm font-semibold text-foreground">{t("What's new")}</p>
                <p className="text-xs text-muted-foreground">{t("You asked. We built it.")}</p>
              </div>
              <div className="flex gap-1 overflow-x-auto px-2 pb-2 sm:flex-col sm:overflow-y-auto sm:px-2 sm:pb-4">
                {list.entries.map((entry) => (
                  <Button className={cn(
                      "shrink-0 rounded-md px-3 py-2 text-start transition-colors duration-fast sm:shrink",
                      entry.id === selected.id ? "bg-accent text-accent-foreground" : "hover:bg-accent/50",
                    )}
                    key={entry.id}
                    type="button"
                    variant="unstyled"
                    onClick={() => setSelectedId(entry.id)}
                  >
                    <span className="block whitespace-nowrap text-sm font-medium sm:whitespace-normal">
                      {entry.title}
                    </span>
                    <span className="block text-xs text-muted-foreground">{formatDate(entry.published_at, intlLocale)}</span>
                  </Button>
                ))}
              </div>
            </div>

            <div className="flex flex-1 flex-col overflow-y-auto p-6">
              <div className="mb-5 flex h-40 items-center justify-center rounded-lg bg-muted">
                <SelectedIcon aria-hidden className="h-14 w-14 text-primary" />
              </div>
              <h2 className="text-lg font-semibold text-foreground">{selected.title}</h2>
              <p className="mt-2 flex-1 text-sm text-muted-foreground">{selected.description}</p>
              <Button asChild className="mt-4 w-fit">
                <Link href={selected.cta_href}>{selected.cta_label}</Link>
              </Button>
            </div>
          </div>
        </DialogContent>
      )}
    </Dialog>
  );
}
