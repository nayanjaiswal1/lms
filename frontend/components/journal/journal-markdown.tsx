import { isValidElement, type ReactNode } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";

import { MermaidDiagram } from "@/components/highlights/mermaid-diagram";
import { cn } from "@/lib/utils";

function mermaidSource(node: ReactNode): string | null {
  if (!isValidElement<{ className?: string; children?: ReactNode }>(node))
    return null;
  if (!node.props.className?.includes("language-mermaid")) return null;
  return (
    typeof node.props.children === "string" ? node.props.children : ""
  ).trim();
}

const components: Components = {
  h1: ({ children }) => (
    <p className="mt-5 text-sm font-semibold text-foreground first:mt-0">
      {children}
    </p>
  ),
  h2: ({ children }) => (
    <p className="mt-5 text-sm font-semibold text-foreground first:mt-0">
      {children}
    </p>
  ),
  h3: ({ children }) => (
    <p className="mt-4 text-sm font-semibold text-foreground first:mt-0">
      {children}
    </p>
  ),
  p: ({ children }) => (
    <p className="mt-2 text-sm leading-relaxed text-muted-foreground first:mt-0">
      {children}
    </p>
  ),
  strong: ({ children }) => (
    <strong className="font-semibold text-foreground">{children}</strong>
  ),
  em: ({ children }) => <em className="italic">{children}</em>,
  ul: ({ children }) => (
    <ul className="mt-2 list-disc space-y-1 ps-5 text-sm leading-relaxed text-muted-foreground first:mt-0">
      {children}
    </ul>
  ),
  ol: ({ children }) => (
    <ol className="mt-2 list-decimal space-y-1 ps-5 text-sm leading-relaxed text-muted-foreground first:mt-0">
      {children}
    </ol>
  ),
  li: ({ children }) => <li>{children}</li>,
  blockquote: ({ children }) => (
    <blockquote className="mt-2 border-s-2 border-border ps-3 text-sm italic text-muted-foreground first:mt-0">
      {children}
    </blockquote>
  ),
  code: ({ children, className }) => (
    <code
      className={cn(
        "rounded-sm bg-muted px-1 py-0.5 font-mono text-xs text-foreground",
        className,
      )}
    >
      {children}
    </code>
  ),
  // Notes can come from the AI connector, so a remote image URL could carry data out or track the
  // reader. Show a link the user must click instead of loading the image on render.
  img: ({ src, alt }) =>
    typeof src === "string" && src.startsWith("https://") ? (
      <a
        className="mt-2 block text-sm text-foreground underline underline-offset-2 first:mt-0 hover:text-primary"
        href={src}
        referrerPolicy="no-referrer"
        rel="noopener noreferrer nofollow"
        target="_blank"
      >
        {alt || "External image"} (opens in a new tab)
      </a>
    ) : null,
  pre: ({ children }) => {
    const chart = mermaidSource(children);
    if (chart)
      return (
        <div className="mt-2 first:mt-0">
          <MermaidDiagram chart={chart} />
        </div>
      );
    return (
      <pre className="mt-2 overflow-x-auto rounded-md bg-muted p-3 font-mono text-xs first:mt-0 [&_code]:bg-transparent [&_code]:p-0">
        {children}
      </pre>
    );
  },
  a: ({ children, href }) => (
    <a
      className="text-foreground underline underline-offset-2 hover:text-primary"
      href={href}
      rel="noopener noreferrer"
      target="_blank"
    >
      {children}
    </a>
  ),
  hr: () => <hr className="my-3 border-border" />,
  table: ({ children }) => (
    <div className="mt-2 overflow-x-auto first:mt-0">
      <table className="w-full border-collapse text-xs">{children}</table>
    </div>
  ),
  th: ({ children }) => (
    <th className="border border-border px-2 py-1 text-start font-semibold text-foreground">
      {children}
    </th>
  ),
  td: ({ children }) => (
    <td className="border border-border px-2 py-1 text-muted-foreground">
      {children}
    </td>
  ),
};

interface JournalMarkdownProps {
  content: string;
}

export function JournalMarkdown({ content }: JournalMarkdownProps) {
  return (
    <div className="min-w-0">
      <ReactMarkdown components={components} remarkPlugins={[remarkGfm]}>
        {content}
      </ReactMarkdown>
    </div>
  );
}
