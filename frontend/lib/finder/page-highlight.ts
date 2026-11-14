// Ctrl+F-style find on the page behind the finder: every match of the typed text is highlighted (CSS Custom
// Highlight API, so the page's DOM is not touched) and the first one is scrolled into view.

const HIGHLIGHT_NAME = "finder-match";
const MAX_MATCHES = 500;
const SKIP_TAGS = new Set(["SCRIPT", "STYLE", "NOSCRIPT", "TEXTAREA", "INPUT"]);

const supported = () => typeof CSS !== "undefined" && "highlights" in CSS && typeof Highlight !== "undefined";

export function clearPageHighlight(): void {
  if (supported()) CSS.highlights.delete(HIGHLIGHT_NAME);
}

/** Highlights `query` inside the page's <main> and scrolls to the first match; returns how many were found. */
export function highlightInPage(query: string): number {
  clearPageHighlight();
  const q = query.trim().toLowerCase();
  const root = document.querySelector("main");
  if (!supported() || !root || q === "") return 0;

  const ranges: Range[] = [];
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node && ranges.length < MAX_MATCHES; node = walker.nextNode()) {
    const parent = node.parentElement;
    if (!parent || SKIP_TAGS.has(parent.tagName) || !parent.checkVisibility()) continue;
    const text = node.textContent?.toLowerCase() ?? "";
    if (text.length !== node.textContent?.length) continue; // case mapping changed the length: offsets would drift
    for (let at = text.indexOf(q); at >= 0 && ranges.length < MAX_MATCHES; at = text.indexOf(q, at + q.length)) {
      const range = new Range();
      range.setStart(node, at);
      range.setEnd(node, at + q.length);
      ranges.push(range);
    }
  }
  if (ranges.length === 0) return 0;
  CSS.highlights.set(HIGHLIGHT_NAME, new Highlight(...ranges));
  ranges[0].startContainer.parentElement?.scrollIntoView({ block: "center" });
  return ranges.length;
}
