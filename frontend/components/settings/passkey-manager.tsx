"use client";

import { useState } from "react";
import { toast } from "sonner";
import { KeyRound, Loader2, MoreVertical } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@nayanjaiswal1/kit/ui/dialog";
import {
  registerPasskeyBeginAction,
  registerPasskeyFinishAction,
  renamePasskeyAction,
  deletePasskeyAction,
} from "@/app/(app)/settings/security/actions";
import {
  passkeysSupported,
  prepareCreationOptions,
  serializeCreatedCredential,
} from "@nayanjaiswal1/kit/lib/webauthn";
import { formatOptionalDate } from "@/components/settings/format-optional-date";
import { useI18n } from "@/lib/i18n/context";

export interface PasskeyCredential {
  id: string;
  nickname: string;
  created_at: string;
  last_used_at: string | null;
  backup_state: boolean;
}

interface PasskeyManagerProps {
  credentials: PasskeyCredential[];
}

type ActiveDialog =
  | { type: "rename"; credential: PasskeyCredential }
  | { type: "delete"; credential: PasskeyCredential }
  | null;

export function PasskeyManager({ credentials }: PasskeyManagerProps) {
  const { t, text, intlLocale } = useI18n();
  const [adding, setAdding] = useState(false);
  const [dialog, setDialog] = useState<ActiveDialog>(null);

  async function handleAdd() {
    if (!passkeysSupported()) {
      toast.error(t("This browser doesn't support passkeys."));
      return;
    }

    setAdding(true);
    try {
      const begin = await registerPasskeyBeginAction();
      if (!begin.ok || !begin.data) {
        toast.error(text(begin.error ?? "Couldn't start passkey registration."));
        return;
      }

      const credential = (await navigator.credentials.create(
        prepareCreationOptions(begin.data.options),
      )) as PublicKeyCredential | null;
      if (!credential) {
        toast.error(t("Passkey registration was cancelled."));
        return;
      }

      const finish = await registerPasskeyFinishAction(
        begin.data.handle,
        "",
        serializeCreatedCredential(credential),
      );
      if (!finish.ok) {
        toast.error(text(finish.error ?? "Couldn't save passkey."));
        return;
      }
      toast.success(t("Passkey added."));
    } catch (err) {
      console.error("[passkey] registration failed:", err);
      const detail = err instanceof Error ? `${err.name}: ${err.message}` : "";
      toast.error(detail ? t("Passkey registration failed: {detail}", { detail }) : t("Passkey registration failed. Please try again."));
    } finally {
      setAdding(false);
    }
  }

  async function handleRename(nickname: string) {
    if (dialog?.type !== "rename") return;
    const result = await renamePasskeyAction(dialog.credential.id, nickname);
    if (result.error) {
      toast.error(text(result.error));
      return;
    }
    toast.success(t("Passkey renamed."));
    setDialog(null);
  }

  async function handleDelete() {
    if (dialog?.type !== "delete") return;
    const result = await deletePasskeyAction(dialog.credential.id);
    setDialog(null);
    if (result.error) {
      toast.error(text(result.error));
      return;
    }
    toast.success(t("Passkey removed."));
  }

  return (
    <section aria-labelledby="passkeys-heading" className="card-base p-6 space-y-5">
      <div className="flex-between gap-4">
        <div>
          <h2 className="text-lg font-semibold text-foreground" id="passkeys-heading">
            {t("Passkeys")}
          </h2>
          <p className="text-sm text-muted-foreground">
            {t("Sign in with Touch ID, Face ID, Windows Hello, or a security key — no password.")}
          </p>
        </div>
        <Button disabled={adding} size="sm" onClick={handleAdd}>
          {adding ? <Loader2 aria-hidden className="animate-spin" /> : <KeyRound aria-hidden className="h-4 w-4" />}
          {t("Add a passkey")}
        </Button>
      </div>

      {credentials.length === 0 ? (
        <p className="text-sm text-muted-foreground empty-state py-6">
          {t("No passkeys yet. Add one for faster, more secure sign-in.")}
        </p>
      ) : (
        <ul className="divide-y divide-border">
          {credentials.map((cred) => (
            <li className="flex-between gap-4 py-3" key={cred.id}>
              <div className="min-w-0">
                <p className="text-sm font-medium text-foreground truncate">{cred.nickname}</p>
                <p className="text-xs text-muted-foreground">
                  {t("Added {added} · Last used {used}", { added: formatOptionalDate(cred.created_at, { t, intlLocale }), used: formatOptionalDate(cred.last_used_at, { t, intlLocale }) })}
                </p>
              </div>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button aria-label={t("Manage {name}", { name: cred.nickname })} className="touch-target" size="icon" variant="ghost">
                    <MoreVertical aria-hidden className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onSelect={() => setDialog({ type: "rename", credential: cred })}>
                    {t("Rename")}
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    className="text-destructive focus:text-destructive"
                    onSelect={() => setDialog({ type: "delete", credential: cred })}
                  >
                    {t("Remove")}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </li>
          ))}
        </ul>
      )}

      <RenameDialog
        credential={dialog?.type === "rename" ? dialog.credential : null}
        key={dialog?.type === "rename" ? dialog.credential.id : "none"}
        onOpenChange={(open) => !open && setDialog(null)}
        onSubmit={handleRename}
      />

      <AlertDialog
        open={dialog?.type === "delete"}
        onOpenChange={(open) => !open && setDialog(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("Remove this passkey?")}</AlertDialogTitle>
            <AlertDialogDescription>
              {dialog?.type === "delete" &&
                t("\"{name}\" will no longer be able to sign in to your account. You can add it again later if you change your mind.", { name: dialog.credential.nickname })}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={handleDelete}
            >
              {t("Remove")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </section>
  );
}

interface RenameDialogProps {
  credential: PasskeyCredential | null;
  onOpenChange: (open: boolean) => void;
  onSubmit: (nickname: string) => void;
}

function RenameDialog({ credential, onOpenChange, onSubmit }: RenameDialogProps) {
  const { t } = useI18n();
  const [nickname, setNickname] = useState(credential?.nickname ?? "");

  return (
    <Dialog open={credential !== null} onOpenChange={onOpenChange}>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>{t("Rename passkey")}</DialogTitle>
        </DialogHeader>
        <Input
          maxLength={80}
          value={nickname}
          onChange={(e) => setNickname(e.target.value)}
        />
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {t("Cancel")}
          </Button>
          <Button disabled={nickname.trim().length === 0} onClick={() => onSubmit(nickname.trim())}>
            {t("Save")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
