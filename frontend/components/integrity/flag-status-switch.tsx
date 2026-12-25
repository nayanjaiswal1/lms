import Link from "next/link";
import { FLAG_STATUSES, type FlagStatus } from "@/lib/integrity/types";
import ROUTES from "@/lib/routes";

const TAB_WIDTH = { width: "6.5rem" } as const;

interface FlagStatusSwitchProps {
  status: FlagStatus;
}

export function FlagStatusSwitch({ status }: FlagStatusSwitchProps) {
  const activeIndex = Math.max(FLAG_STATUSES.findIndex((s) => s.value === status), 0);
  return (
    <nav aria-label="Flag status" className="segmented self-start">
      <span aria-hidden className="segmented-pill" style={{ "--i": activeIndex, ...TAB_WIDTH } as React.CSSProperties} />
      {FLAG_STATUSES.map((s) => (
        <Link aria-current={s.value === status ? "page" : undefined} className="segmented-item text-sm" href={ROUTES.codeSimilarity(s.value)} key={s.value} replace style={TAB_WIDTH}>
          {s.label}
        </Link>
      ))}
    </nav>
  );
}
