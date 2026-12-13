import { cn } from "@/lib/utils";

interface PromptRendererProps {
  text: string;
  textClassName?: string;
}

export function InlineText({ text }: { text: string }) {
  return text.split(/(`[^`\n]+`|\*\*[^*\n]+\*\*)/g).map((chunk, j) => {
    if (chunk.length > 1 && chunk.startsWith("`") && chunk.endsWith("`")) {
      return (
        <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[0.9em]" key={j}>
          {chunk.slice(1, -1)}
        </code>
      );
    }
    if (chunk.length > 3 && chunk.startsWith("**") && chunk.endsWith("**")) {
      return <strong key={j}>{chunk.slice(2, -2)}</strong>;
    }
    return chunk;
  });
}

export function PromptRenderer({ text, textClassName }: PromptRendererProps) {
  const segments = text.split(/(```[\w]*\n[\s\S]*?```)/g).filter(Boolean);
  const hasBlocks = segments.some((s) => s.startsWith("```"));

  const nodes = segments.map((seg, i) => {
    const blockMatch = seg.match(/^```(\w*)\n([\s\S]*?)```$/);
    if (blockMatch) {
      const code = blockMatch[2].replace(/\n$/, "");
      return (
        <pre
          className="overflow-x-auto rounded-md border border-border bg-muted p-4 font-mono text-sm leading-relaxed"
          key={i}
        >
          <code>{code}</code>
        </pre>
      );
    }

    const trimmed = seg.replace(/^\n+|\n+$/g, "");
    if (!trimmed) return null;

    return (
      <p className={cn("whitespace-pre-wrap", textClassName ?? "text-base leading-relaxed")} key={i}>
        <InlineText text={trimmed} />
      </p>
    );
  });

  return <div className={cn("flex flex-col", hasBlocks ? "gap-3" : "gap-1")}>{nodes}</div>;
}
