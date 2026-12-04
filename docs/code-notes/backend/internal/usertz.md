# backend/internal/usertz

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## usertz.go

### `package`

Package usertz resolves the timezone a user's dates should be cut in.

### `type Querier`

Querier is satisfied by *pgxpool.Pool and pgx.Tx.

### `func Location`

Location returns userID's saved user_profiles.timezone, or time.UTC when it
is unset or not a valid IANA zone name.

### `func Today`

Today returns the current date (YYYY-MM-DD) where userID is.
