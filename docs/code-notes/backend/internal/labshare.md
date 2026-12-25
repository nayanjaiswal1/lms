# backend/internal/labshare

The Redis protocol shared by the backend and `cmd/labproxy`. Two proxy replicas may serve the learner and the mentor, so nothing is kept in process memory.

- `lab:share:out:<session>` and `lab:share:in:<session>`: pub/sub to viewers and to the learner's relay.
- `lab:share:seen:<attachment>`: viewer presence, refreshed by the proxy.
- `lab:rec:live:<session>`: recording marker, `<recording>|<start ms>|<run>`. `lab:rec:data:<recording>` and `lab:rec:meta:<recording>`: the buffer.

### `func Append`

A Lua script, so the marker check, the size cap and the write are one step across several terminals and replicas. The marker carries a value for each run: output held by a proxy from before the learner switched recording off does not match the next run and is refused.
