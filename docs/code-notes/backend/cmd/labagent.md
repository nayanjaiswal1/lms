# backend/cmd/labagent

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## main.go

### `package`

Command labagent runs on the dedicated lab host next to the Docker socket and
serves the typed lab-runtime API over mTLS (see internal/labagent).

### `func serverTLS`

serverTLS requires and verifies a client certificate signed by the CA file.
