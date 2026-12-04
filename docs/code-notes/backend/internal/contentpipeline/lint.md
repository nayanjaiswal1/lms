# backend/internal/contentpipeline/lint

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## lab.go

### `const maxLabDurationMinutes, maxLabResets`

Sane ceilings for lab.yaml numerics (max_duration is in minutes). Real
courses top out at 90 minutes and 3 resets.

### `var dangerousKeys`

Container-escape style keys. lab.yaml is strictly decoded at build time so
none of these can be expressed today; rejecting them by name keeps it so if
the schema ever grows a passthrough.

### `func checkLab`

checkLab applies the sandbox rules to one labs/<key>/lab.yaml.

Static mirror of verify.VerifyBundle's tenant rules: a skipped lab fails
unless it is a code lab, and a container lab needs a gradable task.

### `func unpinned`

unpinned returns why an image reference is not pinned, or "" when it is
pinned by digest or by an explicit tag other than latest.

## lint.go

### `package`

Package lint is the static security check over a bundle folder tree. It is
the cheap first line of defence for content that carries markup, scripts and
lab definitions: `mf build` runs it for first-party bundles, `mf lint` runs
it on demand and tenant ingest runs it with Profile.Tenant on every upload.
It never executes anything; behavioural checks stay in `mf verify`.

Rules (Finding.Rule):

	html-tag, html-event-handler, dangerous-url, external-image, tracking-image
	    markup in lessons, quizzes, task text, hints and translations (markup.go)
	secret-*   credentials in lab scripts and lab.yaml (secrets.go)
	lab-*      lab sandbox shape: pinned image, dangerous keys, limits, and for
	           tenants the image allowlist and gradability (lab.go)

### `type Profile`

Profile selects the rule set: first-party bundles are trusted to use any
platform image and may quote JSX such as `<div onClick={...}>` in prose they
wrote themselves, while tenant bundles get the stricter lab and markup rules.

### `type Finding`

Finding is one violation: the tree path, the rule that fired and a message.

### `func Check`

Check lints the tree and returns findings sorted by path then rule; nil when clean.

lab.yaml has no env/command fields, only prose hints: it gets the
credential shapes but not the name=literal heuristic.

identical neighbours: e.g. an opening and a closing tag

### `func Summary`

Summary renders at most max findings, one per line, for an error message.

### `func labPart`

labPart returns the segment after labs/<key>/ ("" when path is not under a lab).

### `func isMarkupFile`

Lesson/quiz/translation/task-text files carry author prose; lab.yaml holds
hints. Starter files (labs/<key>/files/) are deliberately not scanned: they
are student workdir content and security labs plant fake secrets there.

### `func isScriptFile`

Scripts that run in sandboxes plus the lab's yaml definitions.

## lint_test.go

### `func TestCheck`

comma-joined rules, "" = clean

## markup.go

### `var imageHosts`

imageHosts is the explicit allowlist of external image hosts. Relative
paths and data: images are always fine; any other external image is a
tracking/exfiltration channel (it leaks the reader's IP and timing).

### `var reDangerousTag, reSVGActive, reEventHandler, ...`

Raw HTML elements that execute code, load remote content or capture input.

An svg that smuggles script or foreign HTML.

on*= handler inside an opening tag.

javascript:/vbscript:/data:text/html as a link target, reference
definition or href/src-style attribute value.

### `func stripCode`

stripCode blanks fenced and inline code so tutorials may show `<script>`.
Line structure is kept.

### `func checkImage`

checkImage flags external images off the allowlist, and tracker hints on
allowlisted hosts. tag is the whole <img> element ("" for markdown images).

relative path or data: image

### `func checkQuiz`

checkQuiz scans only the text a student sees (prompt, explanation, option
text). test_cases and starter_code are machine data, never rendered, and
XSS tutorials legitimately put payloads there.

## secrets.go

### `var secretPatterns`

Each pattern is a credential shape that has no business in a lab script.
Matches that are obviously dummy (placeholder list below) are allowed.

-----BEGIN [RSA |EC |OPENSSH |...]PRIVATE KEY-----

AWS access key id: AKIA/ASIA + 16 upper-case alphanumerics.

GitHub tokens (ghp_/gho_/ghu_/ghs_/ghr_ + 36+, fine-grained github_pat_), GitLab glpat-.

Slack tokens: xoxb-/xoxp-/xoxa-/xoxr-/xoxs-.

JWT: base64url header starting eyJ, then two more base64url segments.

### `var reAssigned`

password=/api_key=/secret=/token= assigned a literal (shell, yaml or env style).
Group 2 is the assigned value; values starting with $ ` ( { < are not literals.

### `var placeholders`

Substrings that mark a value as a made-up placeholder.

well-known dummy values the first-party labs plant on purpose

### `func isPlaceholder`

too short to be a real credential

### `func redact`

redact keeps findings from echoing a whole credential into logs.
