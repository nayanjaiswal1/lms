# frontend/lib/validation

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## auth.ts

### `import { z } from "zod";`

─────────────────────────────────────────────
Auth validation — single source of truth for the login schema and the
user-facing copy. Imported by BOTH the client form (live validation) and
the server action (boundary validation), so the two never drift.
─────────────────────────────────────────────

### `const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;`

Pragmatic email shape — full RFC 5322 is overkill and rejects valid
addresses. The backend remains the authority on whether the account exists.

### `const MAX_EMAIL_LENGTH = 254;`

Size limits mirror backend/internal/auth/handler.go (MaxEmailLen, MaxPasswordLen).

### `const byteLength = (value: string) => new TextEncoder().encode(value).length;`

The backend counts bytes (bcrypt reads 72 bytes), so the UI must too: 40
emoji are 40 characters but 160 bytes.

### `password: maxPasswordBytes(z.string().min(1, "Enter your password")),`

Login never enforces complexity — that belongs to registration. We only
require a non-empty value so the request is well-formed.

### `export const AUTH_COPY = {`

All user-facing auth copy lives here, never inlined at a call site.

### `export const mfaCodeSchema = z.object({`

Second-factor entry: a 6-digit authenticator code or a recovery code
("xxxxx-xxxxx"). The backend decides which; this only keeps it well-formed.

## leetcode.ts

### `import { z } from "zod";`

LeetCode sync — the link/import schemas (shared by the forms and the server actions, mirroring
backend/internal/leetcode) and the API shapes of /api/leetcode.

### `export function syncSummary({ checked, marked }: LeetcodeSyncResult): string {`

Toast copy for a finished sync.
