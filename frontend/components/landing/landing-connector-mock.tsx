import { Wrench } from "lucide-react";

import { Stagger, StaggerItem } from "@/components/landing/landing-motion";

// Illustrative chat with the student's own Claude/ChatGPT through the AI Connector (MCP).
const TOOLS = ["get_due_revisions", "get_learning_context", "create_calendar_event"] as const;

export function ConnectorMock() {
  return (
    <Stagger className="mx-auto flex w-full max-w-xl flex-col gap-3 text-left">
      <StaggerItem className="self-end rounded-xl bg-foreground px-4 py-3 text-sm font-medium text-background">
        What should I review before Friday&apos;s interview?
      </StaggerItem>
      <StaggerItem className="flex flex-wrap gap-2">
        {TOOLS.slice(0, 2).map((tool) => (
          <span
            className="inline-flex items-center gap-1.5 rounded-full border border-terminal-border bg-terminal px-3 py-1.5 font-mono text-xs text-terminal-foreground"
            key={tool}
          >
            <Wrench aria-hidden className="h-3 w-3" />
            {tool}
          </span>
        ))}
      </StaggerItem>
      <StaggerItem className="max-w-md rounded-xl border border-terminal-border bg-terminal px-4 py-3 text-sm text-terminal-foreground">
        Six cards are due and caching is your weakest topic. I put a 45-minute review block on Thursday evening.
      </StaggerItem>
      <StaggerItem>
        <span className="inline-flex items-center gap-1.5 rounded-full border border-terminal-border bg-terminal px-3 py-1.5 font-mono text-xs text-terminal-foreground">
          <Wrench aria-hidden className="h-3 w-3" />
          {TOOLS[2]}
        </span>
      </StaggerItem>
    </Stagger>
  );
}
