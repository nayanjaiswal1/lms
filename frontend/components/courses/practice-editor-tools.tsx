"use client";

import { AlignLeft, Bookmark, Braces, Maximize2, Minimize2, RotateCcw } from "lucide-react";
import { PracticeIconButton } from "@/components/courses/practice-icon-button";
import { useFullscreen } from "@/hooks/use-fullscreen";

interface PracticeEditorToolsProps {
  bookmarked: boolean;
  onFormat: () => void;
  onToggleBookmark: () => void;
  onRetrieveLast: () => void;
  onReset: () => void;
}

/** The icons above the code: format, bookmark, last submission, reset and full screen. */
export function PracticeEditorTools({ bookmarked, onFormat, onToggleBookmark, onRetrieveLast, onReset }: PracticeEditorToolsProps) {
  const fullscreen = useFullscreen();
  return (
    <div className="flex items-center gap-0.5">
      <PracticeIconButton icon={AlignLeft} label="Format code" onClick={onFormat} />
      <PracticeIconButton
        icon={Bookmark}
        iconClassName={bookmarked ? "fill-current text-warning" : undefined}
        label={bookmarked ? "Remove bookmark" : "Bookmark this problem"}
        pressed={bookmarked}
        onClick={onToggleBookmark}
      />
      <PracticeIconButton icon={Braces} label="Retrieve last submitted code" onClick={onRetrieveLast} />
      <PracticeIconButton icon={RotateCcw} label="Reset to starter code" onClick={onReset} />
      <PracticeIconButton
        icon={fullscreen.isFullscreen ? Minimize2 : Maximize2}
        label={fullscreen.isFullscreen ? "Exit full screen" : "Full screen"}
        onClick={fullscreen.toggle}
      />
    </div>
  );
}
