# backend/internal/contentpipeline/baseline

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## baseline.go

### `package`

Package baseline extracts every row that the generator seeds (id + content
hash of its VALUES tuple) from rendered SQL. It is the single implementation
behind the frozen content/baseline-ids.json oracle read by `mf drift` and the parity tests.

### `var generatedTables`

generatedTables are the tables whose rows carry a canonical.ID primary key
as their first column. Any other INSERT (fixture noise, seed rows) is ignored.

### `type Row`

Row is one seeded row: its id and the sha256 of its VALUES tuple.

### `func skipToken`

skipToken returns the index just past the string literal, dollar-quoted
body, quoted identifier or line comment starting at i, or -1 when src[i]
starts none of them. Unterminated tokens run to end of input; the tuple
parser then reports them.

### `func skipSpace`

skipSpace advances past whitespace and line comments.

### `func splitStatements`

splitStatements splits src on top-level semicolons (outside literals and
parentheses), returning each statement's text.

### `func matchParen`

matchParen returns the index of the ')' closing the '(' at i.

### `func quotedLiteral`

quotedLiteral decodes the '...' literal starting at i and returns its value.

### `type Tuple`

Tuple is one VALUES tuple of an INSERT: its table, column list, the raw SQL
of each value (parallel to Columns) and the whole tuple text.

### `func ExtractRows`

ExtractRows returns one row per VALUES tuple of every generated-table INSERT
in one fixture file.

### `func ExtractTuples`

ExtractTuples returns every VALUES tuple of every INSERT in src whose first
column is "id" (any table, not just the generated ones), with its columns and
per-column values split out, so a caller can compare a rendered row to the
database column by column.

### `func splitValues`

splitValues splits "(a, 'b,c', f(1,2))" into its top-level values.

### `func eachTuple`

eachTuple walks every INSERT of src. strict makes a first column other than
"id" an error (the baseline contract); otherwise such inserts are skipped.

Leading comment lines belong to the statement that follows them.

### `func Sort`

Sort orders rows by (course, entity, id, hash).

### `func CourseCount`

CourseCount returns how many distinct courses a baseline-ids.json covers.
