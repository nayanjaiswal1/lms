import assert from "node:assert/strict";
import { test } from "node:test";
import { sanitizeLessonHtml } from "./sanitize.ts";

void test("sanitizeLessonHtml drops scripts, handlers and javascript: links", () => {
  const out = sanitizeLessonHtml(
    '<script>x()</script><img src="a.png" onerror="x()"><a href="javascript:x()">l</a><iframe src="https://evil.test/"></iframe>',
  );
  assert.doesNotMatch(out, /script|onerror|javascript:|iframe/);
});

void test("sanitizeLessonHtml strips ids, names and non-allowlisted classes", () => {
  const out = sanitizeLessonHtml('<h2 id="__NEXT_DATA__" class="fixed inset-0 callout">t</h2><a name="x">a</a>');
  assert.doesNotMatch(out, /id=|name=|fixed|inset/);
  assert.match(out, /class="callout"/);
});

void test("sanitizeLessonHtml forces noopener on external links and drops target elsewhere", () => {
  const out = sanitizeLessonHtml('<a target="_blank" href="https://ok.test/">a</a><a target="_blank" href="mailto:a@b.test">m</a>');
  assert.match(out, /href="https:\/\/ok\.test\/"[^>]*rel="noopener noreferrer"/);
  assert.equal(out.match(/target=/g)?.length, 1);
});
