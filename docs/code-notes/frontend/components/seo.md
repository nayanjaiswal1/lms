# frontend/components/seo

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## json-ld.tsx

### `const LT_ESCAPE = '${String.fromCharCode(0x5c)}u003c';`

"<" becomes backslash + "u003c" (still valid JSON) so a title like "</script>" cannot close the tag.
