# frontend/lib/algo-visualizer/languages/python

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## lexer.ts

### `const TRIPLE_QUOTED = /("""|''')([\s\S]*?)\1/g;`

Triple-quoted strings (docstrings) span lines but the lexer is line-based: collapse each to "" and keep its newlines so line numbers stay put.

## parser.ts

### `}`

class-level attributes/annotations/docstrings are parsed, not executed

### `private skipAnnotation(): void {`

Skips a type annotation: everything up to a depth-0 `,` `)` `=` `:` or end of line.
