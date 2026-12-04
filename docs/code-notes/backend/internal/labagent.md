# backend/internal/labagent

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## server.go

### `package`

Package labagent is the HTTP front of the lab host's Docker access. It runs
next to the Docker socket and exposes only typed lab operations: the API
server can ask for "start allowed image X" or "exec in lab container Y", but
never supplies a Docker flag, image outside the allowlist, or a container
that is not a lab sandbox.

### `var idPattern, containerIDPattern, ownedPrefixes`

ownedPrefixes are the only container names the agent will touch.

### `type Server`

Server serves the agent API on top of a ContainerRuntime (the real
DockerContainerService in production).

verified caches container IDs already confirmed to be lab sandboxes.

### `func New`

New returns a Server accepting only images in allowedImages.

### `func (Server) Handler`

Handler returns the routed API.

### `func (Server) ValidateStart`

ValidateStart checks a start request and returns nothing but an error: the
agent never echoes request fields into Docker flags, only into the name.

### `func ValidateExec`

ValidateExec checks exec bounds.

### `func ValidateCapture`

ValidateCapture checks capture bounds.

### `func decode`

an unexpected field (e.g. "privileged") is a 400, never ignored

### `func ownedPrefix`

ownedPrefix reports whether prefix is one of (or extends) the lab name prefixes.

### `func (Server) owned`

owned wraps a per-container handler with the "is this a lab sandbox" check,
so the API server cannot exec into or kill the agent's own or any other
container on the lab host.

### `var ErrNoAllowedImages`

ErrNoAllowedImages is returned by main when the allowlist is empty.

### `func ParseAllowedImages`

ParseAllowedImages splits the comma-separated allowlist env value.

## server_test.go

### `type fakeRT`

fakeRT embeds the interface so only the calls under test are implemented.
