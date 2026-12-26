const HEADING = /^h[1-4]$/;
const HEADING_TYPE = /^(?:[^\s:]+:)*!?(?:text-(?:xs|sm|base|lg|[2-9]?xl|\[(?:length:)?[\d.]+[a-z%]+\])(?:\/\S+)?|font-(?:thin|extralight|light|normal|medium|semibold|bold|extrabold|black|\[\d+\]))!?$/;
const RAW_COLOR = /^(?:[^\s:]+:)*!?(?:text|bg|border(?:-[xytblrse])?|ring|ring-offset|outline|fill|stroke|from|via|to|divide|decoration|accent|caret|shadow|placeholder)-(?:(?:red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose|slate|gray|zinc|neutral|stone)-\d{2,3}|white|black)(?:\/\S+)?!?$/;
const DARK_VARIANT = /^(?:[^\s:]+:)*dark:[\w[-]/;
const FIXED_SIZE = /^(?:\S+:)?!?text-\[(?:length:)?[\d.]+(?:px|rem)\]/;

const tokens = (value) => value.split(/\s+/).filter(Boolean);

function headingName(node) {
  let current = node.parent;
  while (current && current.type !== "JSXAttribute") {
    if (current.type === "JSXElement") return null;
    current = current.parent;
  }
  if (current?.name.name !== "className") return null;
  const name = current.parent.name.name;
  return HEADING.test(name) ? name : null;
}

function onStrings(check) {
  return {
    Literal(node) {
      if (typeof node.value === "string") check(node, node.value);
    },
    TemplateElement(node) {
      check(node, node.value.cooked ?? "");
    },
  };
}

const headingType = {
  create(context) {
    return onStrings((node, value) => {
      const found = tokens(value).find((token) => HEADING_TYPE.test(token));
      if (!found) return;
      const heading = headingName(node);
      if (heading) {
        context.report({
          node,
          message: `"${found}" on <${heading}>: use page-title, section-title, subsection-title or section-label, or the bare tag.`,
        });
      }
    });
  },
};

const tokensOnly = {
  create(context) {
    return onStrings((node, value) => {
      for (const token of tokens(value)) {
        if (RAW_COLOR.test(token)) {
          context.report({ node, message: `"${token}" is a raw palette colour: use a token from app/globals.css.` });
        } else if (DARK_VARIANT.test(token)) {
          context.report({ node, message: `"${token}": the .dark tokens in app/globals.css handle dark mode.` });
        } else if (FIXED_SIZE.test(token)) {
          context.report({ node, message: `"${token}" is a fixed text size: use text-xs to text-2xl.` });
        }
      }
    });
  },
};

export default {
  meta: { name: "design-system" },
  rules: { "heading-type": headingType, "tokens-only": tokensOnly },
};
