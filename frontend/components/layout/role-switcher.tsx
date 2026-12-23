"use client";

import { useEffect, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import {
  Crown,
  Eye,
  GraduationCap,
  HeartHandshake,
  Layers,
  LifeBuoy,
  ShieldCheck,
  User,
  UserCog,
  type LucideIcon,
} from "lucide-react";
import {
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import { listMyRolesAction, setActiveRoleAction, type MyRole } from "@/app/actions/role-actions";
import { useIsEntitled } from "@/lib/feature-context";
import { FEATURES } from "@/lib/features";
import { humanizeKey } from "@/lib/humanize";

const ALL_ROLES = "all";

const ROLE_ICONS: Record<string, LucideIcon> = {
  org_owner: Crown,
  tenant_admin: ShieldCheck,
  instructor: GraduationCap,
  mentor: HeartHandshake,
  member: User,
  viewer: Eye,
  support_agent: LifeBuoy,
};

const ICON_CLASS = "h-4 w-4 shrink-0 text-muted-foreground";

export interface MyRolesState {
  roles: MyRole[] | null;
  setRoles: (roles: MyRole[]) => void;
}

export function useMyRoles(): MyRolesState {
  const enabled = useIsEntitled(FEATURES.ROLE_SWITCH);
  const [roles, setRoles] = useState<MyRole[] | null>(null);

  useEffect(() => {
    if (!enabled) return;
    void listMyRolesAction().then((result) => {
      if (result.ok && result.data) setRoles(result.data.roles);
    });
  }, [enabled]);

  return { roles: enabled ? roles : null, setRoles };
}

export function RoleSwitcher({ state }: { state: MyRolesState }) {
  const { roles, setRoles } = state;
  const router = useRouter();
  const [pending, startTransition] = useTransition();

  if (!roles || roles.length < 2) return null;

  const value = roles.find((r) => r.active)?.id ?? ALL_ROLES;

  const switchTo = (next: string) => {
    if (next === value) return;
    const previous = roles;
    setRoles(roles.map((r) => ({ ...r, active: r.id === next })));
    startTransition(async () => {
      const result = await setActiveRoleAction(next === ALL_ROLES ? null : next);
      if (result.error) {
        setRoles(previous);
        toast.error(result.error);
        return;
      }
      router.refresh();
    });
  };

  return (
    <>
      <DropdownMenuSeparator />
      <DropdownMenuLabel className="text-xs font-normal text-muted-foreground">Acting as</DropdownMenuLabel>
      <DropdownMenuRadioGroup value={value} onValueChange={switchTo}>
        <DropdownMenuRadioItem className="touch-target justify-start gap-2" disabled={pending} value={ALL_ROLES}>
          <Layers aria-hidden className={ICON_CLASS} />
          All my roles
        </DropdownMenuRadioItem>
        {roles.map((role) => {
          const Icon = ROLE_ICONS[role.name] ?? UserCog;
          return (
            <DropdownMenuRadioItem key={role.id} className="touch-target justify-start gap-2 capitalize" disabled={pending} value={role.id}>
              <Icon aria-hidden className={ICON_CLASS} />
              {humanizeKey(role.name)}
            </DropdownMenuRadioItem>
          );
        })}
      </DropdownMenuRadioGroup>
    </>
  );
}
