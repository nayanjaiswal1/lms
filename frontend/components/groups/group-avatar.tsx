"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { toast } from "sonner";
import { Camera, Trash2 } from "lucide-react";
import { cn } from "@/lib/utils";
import { useAvatarUpload } from "@/lib/use-avatar-upload";
import { AvatarCropDialog } from "@/components/shared/avatar-crop-dialog";
import { uploadGroupImageAction, deleteGroupImageAction } from "@/lib/groups/actions";

function hashHue(seed: string): number {
  let hash = 0;
  for (let i = 0; i < seed.length; i++) {
    hash = (hash << 5) - hash + seed.charCodeAt(i);
    hash |= 0;
  }
  return Math.abs(hash) % 360;
}

function getInitials(name: string): string {
  return name
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((w) => w[0].toUpperCase())
    .join("");
}

const SIZE_MAP = {
  sm: { outer: "h-10 w-10", text: "text-sm", icon: 14 },
  md: { outer: "h-14 w-14", text: "text-lg", icon: 16 },
  lg: { outer: "h-24 w-24", text: "text-2xl", icon: 18 },
} as const;

interface GroupAvatarProps {
  groupId: string;
  name: string;
  imageUrl?: string | null;
  size?: "sm" | "md" | "lg";
  /** Shows the upload/remove controls. Only meaningful for staff on the group's own pages. */
  editable?: boolean;
}

export function GroupAvatar({
  groupId,
  name,
  imageUrl = null,
  size = "sm",
  editable = false,
}: GroupAvatarProps) {
  const {
    preview,
    loadFailed,
    setLoadFailed,
    pendingFile,
    isUploading,
    inputRef,
    handleFileChange,
    handleCropCancel,
    handleCropConfirm,
  } = useAvatarUpload({
    uploadAction: async (formData) => {
      const result = await uploadGroupImageAction(groupId, formData);
      if (result.error) {
        toast.error(result.error);
        return;
      }
      toast.success("Group image updated.");
    },
  });

  async function handleRemove() {
    const result = await deleteGroupImageAction(groupId);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Group image removed.");
  }

  const { outer, text, icon } = SIZE_MAP[size];
  const displaySrc = preview ?? imageUrl;
  const hue = hashHue(groupId);

  return (
    <div className={cn("relative shrink-0", outer)}>
      {displaySrc && !loadFailed ? (
        // oxlint-disable-next-line @next/next/no-img-element
        <img
          alt={`${name} cover`}
          className="h-full w-full rounded-full object-cover"
          src={displaySrc}
          onError={() => setLoadFailed(true)}
        />
      ) : (
        // Deterministic hash-based color, guarantees every group without a
        // custom image still gets a stable, visually distinct fallback.
        <div
          aria-label={`${name} avatar`}
          className={cn(
            "flex h-full w-full items-center justify-center rounded-full font-semibold text-primary-foreground select-none",
            text,
          )}
          // eslint-disable-next-line no-restricted-syntax -- deterministic hash-derived hue gives every group a stable distinct fallback color, impossible as a static token
          style={{ backgroundColor: `hsl(${hue}, 55%, 40%)` }}
        >
          {getInitials(name)}
        </div>
      )}

      {editable && (
        <>
          <input
            accept="image/jpeg,image/png,image/webp"
            aria-label="Upload group image"
            className="sr-only"
            name="avatar"
            ref={inputRef}
            type="file"
            onChange={handleFileChange}
          />
          <Button
            aria-label="Change group image"
            className="absolute bottom-0 right-0 flex h-7 w-7 items-center justify-center rounded-full border border-border bg-background hover:bg-muted transition-colors duration-fast touch-target disabled:opacity-50"
            disabled={isUploading}
            type="button"
            variant="unstyled"
            onClick={() => inputRef.current?.click()}
          >
            <Camera className="text-foreground" size={icon} />
          </Button>
          {displaySrc && (
            <Button
              aria-label="Remove group image"
              className="absolute bottom-0 left-0 flex h-7 w-7 items-center justify-center rounded-full border border-border bg-background hover:bg-muted transition-colors duration-fast touch-target"
              type="button"
              variant="unstyled"
              onClick={handleRemove}
            >
              <Trash2 className="text-destructive" size={icon} />
            </Button>
          )}
          <AvatarCropDialog
            file={pendingFile}
            onCancel={handleCropCancel}
            onConfirm={handleCropConfirm}
          />
        </>
      )}
    </div>
  );
}
