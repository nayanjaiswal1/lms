import { marked, type Token, type Tokens } from "marked";
import type { ContentBlock } from "@/lib/courses/draft-types";
import { sanitizeLessonHtml } from "@/lib/courses/sanitize";

function youtubeEmbedUrl(videoId: string): string {
  return `https://www.youtube-nocookie.com/embed/${videoId}?rel=0&modestbranding=1`;
}

export interface TocEntry {
  id: string;
  text: string;
  level: 2 | 3;
}

export interface KnowledgeCheckQuestion {
  id: string;
  type: "mcq" | "sql";
  prompt: string;
  options?: { id: string; text: string }[];
  explanation?: string;
  starter?: string;
  solution?: string;
}

export interface CodeVariant {
  language: string;
  code: string;
}

export type Segment =
  | { type: "html"; html: string }
  | { type: "code"; variants: CodeVariant[] }
  | { type: "sql-try"; query: string }
  | { type: "sql-challenge"; prompt: string; starter: string; solution: string }
  | { type: "knowledge-check"; questions: KnowledgeCheckQuestion[] }
  | { type: "image"; src: string; alt: string; caption?: string; headingId: string | null }
  | { type: "lab-task"; position: number }
  | { type: "lab-launch" };

function parseSqlChallenge(source: string): { prompt: string; starter: string; solution: string } {
  const sections: Record<"prompt" | "starter" | "solution", string[]> = { prompt: [], starter: [], solution: [] };
  let current: "prompt" | "starter" | "solution" = "prompt";
  for (const line of source.split("\n")) {
    const marker = line.trim().toLowerCase().match(/^--\s*(prompt|starter|solution)\s*$/);
    if (marker) {
      current = marker[1] as "prompt" | "starter" | "solution";
      continue;
    }
    sections[current].push(line);
  }
  return {
    prompt: sections.prompt.join("\n").trim(),
    starter: sections.starter.join("\n").trim(),
    solution: sections.solution.join("\n").trim(),
  };
}

function parseKnowledgeCheck(source: string): KnowledgeCheckQuestion[] {
  const parsed = JSON.parse(source) as { questions: (KnowledgeCheckQuestion & { correct?: string })[] };
  return parsed.questions.map(({ correct: _correct, ...question }) => question);
}

interface ParsedModuleContent {
  segments: Segment[];
  toc: TocEntry[];
}

function slugify(text: string): string {
  return text
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/(^-|-$)/g, "");
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function blockToHtml(block: ContentBlock): string {
  switch (block.type) {
    case "paragraph":
      return block.text ? (marked.parse(block.text, { async: false, gfm: true }) as string) : "";
    case "heading": {
      const inline = marked.parseInline(block.text, { async: false, gfm: true }) as string;
      return `<${block.level}>${inline}</${block.level}>`;
    }
    case "callout": {
      const inline = marked.parse(block.text, { async: false, gfm: true }) as string;
      return `<div class="callout callout-${block.variant}">${inline}</div>`;
    }
    case "youtube": {
      if (!block.videoId) return "";
      const caption = block.caption ? `<p class="media-caption">${escapeHtml(block.caption)}</p>` : "";
      return `<div class="media-embed"><iframe src="${escapeHtml(youtubeEmbedUrl(block.videoId))}" title="YouTube video" allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture" allowfullscreen></iframe></div>${caption}`;
    }
    case "video": {
      if (!block.url) return "";
      const caption = block.title ? `<p class="media-caption">${escapeHtml(block.title)}</p>` : "";
      return `<div class="media-embed"><video src="${escapeHtml(block.url)}" controls></video></div>${caption}`;
    }
    case "pdf": {
      if (!block.url) return "";
      return `<a class="file-card" href="${escapeHtml(block.url)}" target="_blank" rel="noopener noreferrer">${escapeHtml(block.title || "View PDF")}</a>`;
    }
    case "download": {
      if (!block.url) return "";
      const description = block.description ? ` — ${escapeHtml(block.description)}` : "";
      return `<a class="file-card" href="${escapeHtml(block.url)}" download>${escapeHtml(block.filename || "Download")}${description}</a>`;
    }
    case "divider":
      return "<hr />";
    case "code":
    case "image":
      return "";
  }
}

function blocksToSegments(blocks: ContentBlock[]): Segment[] {
  const segments: Segment[] = [];
  let htmlBatch: string[] = [];

  const flush = () => {
    if (htmlBatch.length === 0) return;
    segments.push({ type: "html", html: htmlBatch.join("\n") });
    htmlBatch = [];
  };

  for (const block of blocks) {
    if (block.type === "code") {
      flush();
      segments.push({ type: "code", variants: [{ language: block.language, code: block.code }] });
    } else if (block.type === "image") {
      if (!block.url) continue;
      flush();
      segments.push({
        type: "image",
        src: block.url,
        alt: block.alt,
        caption: block.caption || undefined,
        headingId: null,
      });
    } else {
      const html = blockToHtml(block);
      if (html) htmlBatch.push(html);
    }
  }
  flush();
  return segments;
}

function soleImage(token: Token): Tokens.Image | null {
  if (token.type !== "paragraph") return null;
  const meaningful = (token.tokens ?? []).filter(
    (t) => !(t.type === "text" && t.raw.trim() === ""),
  );
  if (meaningful.length === 1 && meaningful[0].type === "image") {
    return meaningful[0] as Tokens.Image;
  }
  return null;
}

function markdownToSegments(body: string): Segment[] {
  const lexed = marked.lexer(body, { gfm: true });
  const firstIndex = lexed.findIndex((t) => t.type !== "space");
  const tokens = firstIndex !== -1 && lexed[firstIndex].type === "heading" && (lexed[firstIndex] as Tokens.Heading).depth === 1 ? lexed.slice(firstIndex + 1) : lexed;
  const segments: Segment[] = [];
  let batch: Token[] = [];

  const flush = () => {
    if (batch.length === 0) return;
    segments.push({ type: "html", html: marked.parser(batch, { async: false, gfm: true }) as string });
    batch = [];
  };

  for (const token of tokens) {
    if (token.type === "code") {
      const fenceInfo = ((token.lang as string | undefined) ?? "").trim();
      const spaceIdx = fenceInfo.indexOf(" ");
      const language = spaceIdx === -1 ? fenceInfo : fenceInfo.slice(0, spaceIdx);
      const isVariantContinuation = spaceIdx !== -1 && fenceInfo.slice(spaceIdx + 1).trim() === "+";
      const normalizedLang = language.trim().toLowerCase();
      if (normalizedLang === "sql-try") {
        flush();
        segments.push({ type: "sql-try", query: token.text });
      } else if (normalizedLang === "sql-challenge") {
        flush();
        segments.push({ type: "sql-challenge", ...parseSqlChallenge(token.text) });
      } else if (normalizedLang === "knowledge-check") {
        flush();
        segments.push({ type: "knowledge-check", questions: parseKnowledgeCheck(token.text) });
      } else {
        const last = segments[segments.length - 1];
        if (isVariantContinuation && batch.length === 0 && last?.type === "code") {
          last.variants.push({ language, code: token.text });
        } else {
          flush();
          segments.push({ type: "code", variants: [{ language, code: token.text }] });
        }
      }
      continue;
    }
    if (token.type === "space") continue;
    if (token.type === "paragraph") {
      if (token.raw.trim() === "[[lab]]") {
        flush();
        segments.push({ type: "lab-launch" });
        continue;
      }
      const match = token.raw.trim().match(/^\[\[lab-task:(\d+)\]\]$/);
      if (match) {
        flush();
        segments.push({ type: "lab-task", position: Number(match[1]) });
        continue;
      }
    }
    const image = soleImage(token);
    if (image) {
      flush();
      segments.push({
        type: "image",
        src: image.href,
        alt: image.text,
        caption: image.title ?? undefined,
        headingId: null,
      });
      continue;
    }
    batch.push(token);
  }
  flush();
  return segments;
}

function annotate(segments: Segment[]): ParsedModuleContent {
  const toc: TocEntry[] = [];
  const seen = new Map<string, number>();
  let lastHeadingId: string | null = null;

  const annotated = segments.map((segment): Segment => {
    if (segment.type === "image") {
      return { ...segment, headingId: lastHeadingId };
    }
    if (segment.type !== "html") return segment;

    const html = sanitizeLessonHtml(segment.html)
      .replace(/<h([23])>(.*?)<\/h\1>/g, (_match, level: string, inner: string) => {
      const text = inner.replace(/<[^>]+>/g, "");
      const base = slugify(text);
      const count = seen.get(base) ?? 0;
      seen.set(base, count + 1);
      const id = count > 0 ? `${base}-${count}` : base;

      toc.push({ id, text, level: Number(level) as 2 | 3 });
      lastHeadingId = id;
      return `<h${level} id="${id}">${inner}</h${level}>`;
      });

    return { type: "html", html };
  });

  return { segments: annotated, toc };
}

export function renderModuleMarkdown(body: string): ParsedModuleContent {
  let parsed: unknown;
  try {
    parsed = JSON.parse(body);
  } catch {
    parsed = null;
  }

  const segments = Array.isArray(parsed)
    ? blocksToSegments(parsed as ContentBlock[])
    : markdownToSegments(body);

  return annotate(segments);
}
