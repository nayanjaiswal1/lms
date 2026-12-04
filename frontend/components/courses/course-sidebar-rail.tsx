"use client";

import { useRef, useState } from "react";
import Link from "next/link";
import { ArrowLeft, PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { BrandMark } from "@/components/shared/brand-mark";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CourseSidebar } from "@/components/courses/course-sidebar";
import type { CourseTree, ModuleProgress } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

interface Props {
  course: CourseTree;
  currentModuleId: string;
  isEnrolled: boolean;
  progress: ModuleProgress[];
  /** Initial state only; change the element's `key` to apply a new default. */
  defaultCollapsed?: boolean;
}

const MIN_WIDTH = 240;
const MAX_WIDTH = 480;
const DEFAULT_WIDTH = 288;
const COLLAPSED_WIDTH = 44;

// Desktop rail for the course-learn page — flush against the viewport edge
// (replaces the product sidebar there) with its own back-to-dashboard link,
// course module tree, a drag handle to resize, and a collapse button that
// leaves a slim strip with the expand button.
export function CourseSidebarRail({
  course,
  currentModuleId,
  isEnrolled,
  progress,
  defaultCollapsed = false,
}: Props) {
  const [width, setWidth] = useState(DEFAULT_WIDTH);
  const [collapsed, setCollapsed] = useState(defaultCollapsed);
  const dragStart = useRef<{ x: number; width: number } | null>(null);

  function handlePointerDown(e: React.PointerEvent<HTMLDivElement>) {
    e.currentTarget.setPointerCapture(e.pointerId);
    dragStart.current = { x: e.clientX, width };
  }

  function handlePointerMove(e: React.PointerEvent<HTMLDivElement>) {
    if (!dragStart.current) return;
    const next = dragStart.current.width + (e.clientX - dragStart.current.x);
    setWidth(Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, next)));
  }

  function handlePointerUp(e: React.PointerEvent<HTMLDivElement>) {
    dragStart.current = null;
    e.currentTarget.releasePointerCapture(e.pointerId);
  }

  return (
    <aside
      className="relative hidden shrink-0 lg:-my-8 lg:-ml-8 lg:sticky-rail lg:top-0 lg:flex lg:h-dvh lg:flex-col lg:overflow-hidden lg:border-r lg:border-sidebar-border lg:bg-sidebar"
      // eslint-disable-next-line no-restricted-syntax -- resizable rail width is user-driven, not expressible as a static class
      style={{ width: collapsed ? COLLAPSED_WIDTH : width }}
    >
      {collapsed ? (
        <Button
          aria-label="Expand course sidebar"
          className="m-1 touch-target"
          size="icon"
          variant="ghost"
          onClick={() => setCollapsed(false)}
        >
          <PanelLeftOpen aria-hidden className="h-4 w-4" />
        </Button>
      ) : (
        <>
          <div className="flex shrink-0 items-center border-b border-sidebar-border">
            <Link
              aria-label="Back to dashboard"
              className="flex min-w-0 flex-1 items-center gap-2 px-5 py-5 transition-colors duration-fast hover:bg-muted"
              href={ROUTES.DASHBOARD}
            >
              <ArrowLeft
                aria-hidden
                className="h-4 w-4 shrink-0 text-muted-foreground"
              />
              <BrandMark />
            </Link>
            <Button
              aria-label="Collapse course sidebar"
              className="mx-1 touch-target"
              size="icon"
              variant="ghost"
              onClick={() => setCollapsed(true)}
            >
              <PanelLeftClose aria-hidden className="h-4 w-4" />
            </Button>
          </div>

          <div className="overflow-y-auto">
            <CourseSidebar
              course={course}
              currentModuleId={currentModuleId}
              isEnrolled={isEnrolled}
              progress={progress}
            />
          </div>

          {/* eslint-disable jsx-a11y/prefer-tag-over-role -- drag-to-resize handle needs pointer capture and aria-orientation; native <hr> is a non-interactive separator */}
          <div
            aria-label="Resize course sidebar"
            aria-orientation="vertical"
            className="absolute inset-y-0 right-0 z-raised w-1.5 cursor-col-resize touch-none hover:bg-primary/40"
            role="separator"
            onPointerDown={handlePointerDown}
            onPointerMove={handlePointerMove}
            onPointerUp={handlePointerUp}
          />
          {/* eslint-enable jsx-a11y/prefer-tag-over-role */}
        </>
      )}
    </aside>
  );
}
