import { cn } from "@/lib/utils";

// Hero stage: what an org admin sees on the members page. Illustrative, static, aria-hidden.
const MEMBERS = [
  { name: "Anita Rao", role: "Admin", batch: "All batches", tint: "bg-fanout-clay-tint" },
  { name: "Dev Malhotra", role: "Instructor", batch: "Backend 7", tint: "bg-fanout-sun-tint" },
  { name: "Sana Iyer", role: "Mentor", batch: "Backend 7", tint: "bg-fanout-sky-tint" },
  { name: "Kabir Shah", role: "Student", batch: "Backend 7", tint: "bg-fanout-olive-tint" },
  { name: "Meera Nair", role: "Student", batch: "Data 3", tint: "bg-fanout-olive-tint" },
] as const;

const ROW = "grid grid-cols-[1fr_auto] items-center gap-4 px-5 sm:grid-cols-[2fr_1fr_1fr]";

export function OrgMembersMock() {
  return (
    <div aria-hidden className="overflow-hidden rounded-xl border border-border bg-card text-left shadow-lg">
      <div className="flex items-center justify-between gap-3 border-b border-border bg-muted px-5 py-4">
        <p className="text-sm font-semibold">Acme Institute · Members</p>
        <span className="rounded-md bg-foreground px-3 py-1.5 text-xs font-medium text-background">Invite members</span>
      </div>
      <div className={cn(ROW, "py-3 font-mono text-xs uppercase tracking-widest text-muted-foreground")}>
        <span>Name</span>
        <span>Role</span>
        <span className="hidden sm:block">Batch</span>
      </div>
      <ul className="divide-y divide-border border-t border-border">
        {MEMBERS.map(({ name, role, batch, tint }) => (
          <li className={cn(ROW, "py-3.5 text-sm")} key={name}>
            <span className="font-medium">{name}</span>
            <span>
              <span className={cn(tint, "rounded-full px-3 py-1 text-xs font-medium")}>{role}</span>
            </span>
            <span className="hidden text-muted-foreground sm:block">{batch}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
