"use client";

import Link from "next/link";
import { HoverCard, HoverCardContent, HoverCardTrigger } from "@nayanjaiswal1/kit/ui/hover-card";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import ROUTES from "@/lib/routes";
import type { InstructorPreview } from "@/lib/server/courses";
import { useI18n } from "@/lib/i18n/context";

interface InstructorHoverProps {
  name: string;
  instructor?: InstructorPreview;
}

export function InstructorHover({ name, instructor }: InstructorHoverProps) {
  const { t, plural } = useI18n();
  const label = <span className="min-w-0 break-words">{t("By {name}", { name })}</span>;
  if (!instructor) return label;

  return (
    <HoverCard closeDelay={100} openDelay={250}>
      <HoverCardTrigger asChild>
        <button className="relative z-raised min-w-0 cursor-default break-words text-start hover:text-foreground hover:underline focus-visible:text-foreground" type="button">
          {t("By {name}", { name })}
        </button>
      </HoverCardTrigger>
      <HoverCardContent>
        <div className="flex flex-col gap-3">
          <div className="flex min-w-0 items-center gap-3">
            <ProfileAvatar avatarUrl={instructor.avatar_url} name={name} size="sm" />
            <div className="min-w-0">
              <p className="truncate font-medium text-foreground">{name}</p>
              {instructor.headline && (
                <p className="truncate text-xs text-muted-foreground">{instructor.headline}</p>
              )}
            </div>
          </div>
          {instructor.bio && <p className="line-clamp-3 text-sm text-muted-foreground">{instructor.bio}</p>}
          <div className="flex items-center justify-between text-xs text-muted-foreground">
            <span>
              {plural({ one: "{count} published course", other: "{count} published courses" }, instructor.course_count)}
            </span>
            {instructor.profile_slug && (
              <Link className="font-medium text-primary hover:underline" href={ROUTES.publicProfile(instructor.profile_slug)}>
                {t("View profile")}
              </Link>
            )}
          </div>
        </div>
      </HoverCardContent>
    </HoverCard>
  );
}
