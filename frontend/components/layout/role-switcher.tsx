"use client";

import { useEffect, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import {
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import { listMyRolesAction, setActiveRoleAction, type MyRole } from "@/app/actions/role-actions";
import { useIsEntitled } from "@/lib/feature-context";
import { FEATURES } from "@/lib/features";

const ALL_ROLES = "all";

export function RoleSwitcher() {
  const enabled = useIsEntitled(FEATURES.ROLE_SWITCH);
  const router = useRouter();
  const [roles, setRoles] = useState<MyRole[] | null>(null);
  const [pending, startTransition] = useTransition();

  useEffect(() => {
    if (!enabled) return;
    void listMyRolesAction().then((result) => {
      if (result.ok && result.data) setRoles(result.data.roles);
    });
  }, [enabled]);

  if (!enabled || !roles || roles.length < 2) return null;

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
        <DropdownMenuRadioItem className="touch-target" disabled={pending} value={ALL_ROLES}>
          All my roles
        </DropdownMenuRadioItem>
        {roles.map((role) => (
          <DropdownMenuRadioItem key={role.id} className="touch-target capitalize" disabled={pending} value={role.id}>
            {role.name.replaceAll("_", " ")}
          </DropdownMenuRadioItem>
        ))}
      </DropdownMenuRadioGroup>
    </>
  );
}
