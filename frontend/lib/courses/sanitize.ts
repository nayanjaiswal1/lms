import sanitizeHtml from "sanitize-html";

const YOUTUBE_EMBED_PREFIX = "https://www.youtube-nocookie.com/embed/";

const OPTIONS: sanitizeHtml.IOptions = {
  allowedTags: [
    ...sanitizeHtml.defaults.allowedTags,
    "img", "h1", "h2", "h3", "h4", "h5", "h6", "details", "summary", "kbd", "mark",
    "sup", "sub", "del", "figure", "figcaption", "video", "iframe", "u", "s",
  ],
  allowedAttributes: {
    a: ["href", "title", "class", "target", "rel", "download"],
    img: ["src", "alt", "title", "width", "height", "loading"],
    video: ["src", "controls"],
    iframe: ["src", "title", "allow", "allowfullscreen"],
    th: ["align", "colspan", "rowspan"],
    td: ["align", "colspan", "rowspan"],
    code: ["class"],
    "*": ["class"],
  },
  allowedClasses: {
    "*": ["media-embed", "media-caption", "file-card", "callout", "callout-info", "callout-warning", "callout-tip", "callout-danger"],
    code: ["language-*"],
  },
  transformTags: {
    a: (tagName, attribs) => {
      if (/^https?:\/\//i.test(attribs.href ?? "") && attribs.download === undefined) {
        return { tagName, attribs: { ...attribs, target: "_blank", rel: "noopener noreferrer" } };
      }
      const { target: _target, rel: _rel, ...rest } = attribs;
      return { tagName, attribs: rest };
    },
  },
  allowedSchemes: ["http", "https", "mailto"],
  allowedSchemesByTag: { img: ["http", "https"], video: ["http", "https"] },
  allowProtocolRelative: false,
  allowedIframeHostnames: ["www.youtube-nocookie.com"],
  exclusiveFilter: (frame) =>
    frame.tag === "iframe" && !(frame.attribs.src ?? "").startsWith(YOUTUBE_EMBED_PREFIX),
};

export function sanitizeLessonHtml(html: string): string {
  return sanitizeHtml(html, OPTIONS);
}
