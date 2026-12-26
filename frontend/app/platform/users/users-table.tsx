"use client";

import { useState } from "react";
import Link from "next/link";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { TierSelector } from "@/components/shared/tier-selector";
import ROUTES from "@/lib/routes";
import type { PricingTier } from "@/lib/server/pricing";
import { TIER_REASON_MAX, USER_BULK_MAX, capSelection, type PlatformUser } from "@/lib/platform-users";
import { bulkSetUserTierAction, setUserTierAction } from "./actions";
import { SessionLimitInput } from "./session-limit-input";
import { TierHistoryDialog } from "./tier-history-dialog";
import { EmailText } from "@/components/shared/email-text";

interface UsersTableProps {
  users: PlatformUser[];
  tiers: PricingTier[];
  canOpenDetail: boolean;
}

export function UsersTable({ users, tiers, canOpenDetail }: UsersTableProps) {
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [reason, setReason] = useState("");

  const toggle = (id: string, on: boolean) =>
    setSelected((prev) => {
      const next = new Set(prev);
      if (on) next.add(id);
      else next.delete(id);
      return next;
    });
  const allSelected = users.length > 0 && users.every((u) => selected.has(u.id));
  const { ids, capped } = capSelection(selected);

  if (users.length === 0) {
    return (
      <div className="empty-state">
        <p className="text-muted-foreground">No students match that search.</p>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="card-base flex flex-col gap-3 p-4 sm:flex-row sm:items-center">
        <Input
          aria-label="Reason (optional)"
          className="w-full sm:w-80"
          maxLength={TIER_REASON_MAX}
          onChange={(e) => setReason(e.target.value)}
          placeholder="Reason (optional, kept in history)"
          value={reason}
        />
        {selected.size > 0 && (
          <>
            <TierSelector
              ariaLabel={`Move ${ids.length} selected to a tier`}
              onSelect={async (tierId) => {
                const res = await bulkSetUserTierAction(ids, reason, tierId);
                if (!res.error) setSelected(new Set());
                return res;
              }}
              placeholder={`Move ${ids.length} selected to…`}
              successMessage="Selected students moved."
              tiers={tiers}
            />
            {capped && (
              <p className="text-sm text-muted-foreground">
                Only the first {USER_BULK_MAX} selected students are moved at once.
              </p>
            )}
          </>
        )}
      </div>

      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
              <th className="pb-2 pe-4">
                <Checkbox
                  aria-label="Select all"
                  checked={allSelected}
                  onCheckedChange={(on) => setSelected(on === true ? new Set(users.map((u) => u.id)) : new Set())}
                />
              </th>
              <th className="pb-2 pe-6 font-medium">Name</th>
              <th className="pb-2 pe-6 font-medium">Email</th>
              <th className="pb-2 pe-6 font-medium">Plan</th>
              <th className="pb-2 pe-6 font-medium">Change plan</th>
              <th className="pb-2 pe-6 font-medium">Device limit</th>
              <th className="pb-2 font-medium">History</th>
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr className="whitespace-nowrap border-b border-border last:border-0 hover:bg-muted/50" key={u.id}>
                <td className="py-3 pe-4">
                  <Checkbox
                    aria-label={`Select ${u.name}`}
                    checked={selected.has(u.id)}
                    onCheckedChange={(on) => toggle(u.id, on === true)}
                  />
                </td>
                <td className="py-3 pe-6 font-medium">
                  {canOpenDetail ? (
                    <Link className="hover:underline" href={ROUTES.platformUser(u.id)}>
                      {u.name}
                    </Link>
                  ) : (
                    u.name
                  )}
                </td>
                <td className="py-3 pe-6 text-muted-foreground"><EmailText email={u.email} /></td>
                <td className="py-3 pe-6">
                  <Badge variant="secondary">{u.tier_name}</Badge>
                </td>
                <td className="py-3 pe-6">
                  <TierSelector
                    ariaLabel={`Plan for ${u.name}`}
                    currentTierId={u.tier_id}
                    onSelect={(tierId) => setUserTierAction(u.id, reason, tierId)}
                    tiers={tiers}
                  />
                </td>
                <td className="py-3 pe-6">
                  <SessionLimitInput override={u.session_limit_override} userId={u.id} userName={u.name} />
                </td>
                <td className="py-3">
                  <TierHistoryDialog userId={u.id} userName={u.name} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
    </div>
  );
}
