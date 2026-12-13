# backend/internal/codefile

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## codefile.go

### `func Name`

Name gives the source file sent to Piston a conventional name for its
language (main.py, main.go, Main.java, ...). For Java it uses the first
top-level public class, interface, enum or record, since javac expects the
file to be named after it; with none it falls back to Main.java. Both Piston
clients (labs snippets/verification and assessment runs) use it, so compiler
messages point at a real file name instead of file0.code.
