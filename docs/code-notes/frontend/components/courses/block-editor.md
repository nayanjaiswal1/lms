# frontend/components/courses/block-editor

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## file-blocks.tsx

### `interface AssetInputProps {`

─── Shared: upload-or-url input ─────────────────────────────────────────────

### `interface PdfProps { block: PdfBlock; onChange: (b: PdfBlock) => void; onFile: (blockId...`

─── PDF block ────────────────────────────────────────────────────────────────

### `interface DownloadProps { block: DownloadBlock; onChange: (b: DownloadBlock) => void; o...`

─── Download block ───────────────────────────────────────────────────────────

### `interface CodeProps { block: CodeBlock; onChange: (b: CodeBlock) => void }`

─── Code block ───────────────────────────────────────────────────────────────

## index.tsx

### `const BLOCK_MENU: { type: ContentBlock["type"]; icon: React.ComponentType<{ className?:...`

─── Block picker ─────────────────────────────────────────────────────────────

### `interface BlockItemProps {`

─── Block renderer ───────────────────────────────────────────────────────────

### `interface BlockEditorProps {`

─── Main editor ──────────────────────────────────────────────────────────────

### `void import("@/lib/courses/draft-types").then(({ makeBlock }) => {`

Import dynamically to avoid circular dep issue — type comes from draft-types

## media-blocks.tsx

### `interface AssetInputProps {`

─── Shared: upload-or-url tabs ───────────────────────────────────────────────

### `interface ImageProps {`

─── Image block ──────────────────────────────────────────────────────────────

### `interface YouTubeProps {`

─── YouTube block ────────────────────────────────────────────────────────────

### `interface VideoProps {`

─── Uploaded video block ─────────────────────────────────────────────────────

## text-blocks.tsx

### `interface ParagraphProps { block: ParagraphBlock; onChange: (b: ParagraphBlock) => void }`

─── Paragraph ───────────────────────────────────────────────────────────────

### `interface HeadingProps { block: HeadingBlock; onChange: (b: HeadingBlock) => void }`

─── Heading ─────────────────────────────────────────────────────────────────

### `export function DividerBlockEditor(_: { block: DividerBlock }) {`

─── Divider ─────────────────────────────────────────────────────────────────

### `const CALLOUT_STYLES: Record<CalloutVariant, string> = {`

─── Callout ─────────────────────────────────────────────────────────────────
