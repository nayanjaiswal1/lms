# backend/internal/labs

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## activity_capture.go

### `const ideActivityLogPath, ideActivityLogReadBytes`

ideActivityLogPath is where the lab IDE's mindforge-activity extension
appends one JSON event per line (lab-images/lab-debug/ide-extensions).

ideActivityLogReadBytes bounds how much of the log one capture reads —
the log is student-writable, so it is validated like any client batch.

### `func parseIDEActivityLog`

parseIDEActivityLog turns the IDE's activity log into validated events:
malformed lines and anything normalizeActivity rejects are dropped, never
stored, and at most ActivityMaxPerSession events are kept.

### `func (SandboxCloser) captureIDEActivity`

captureIDEActivity stores the IDE-side activity (file opens, large inserts)
of a mission session before its sandbox is killed. Best-effort like the diff
snapshot: failures are logged and never block closing the session.

## agent_client.go

### `type AgentClient`

AgentClient implements ContainerRuntime by calling the lab agent on the lab
host over mTLS, so the app host never holds a Docker socket.

### `type AgentClientConfig`

AgentClientConfig holds the agent URL and mTLS material paths.

### `const agentRequestSlack`

agentRequestSlack is HTTP headroom beyond an exec's own timeout.

### `func NewAgentClient`

NewAgentClient builds a client trusting only CAFile for the server and
presenting CertFile/KeyFile as its identity.

### `func (AgentClient) List`

same fail-toward-"just created" rule as DockerContainerService.List

### `func (AgentClient) Classify`

Classify resolves locally: profiles are config both sides share, and the
agent re-resolves them itself when it builds the container.

## agent_proto.go

### `const AgentPathContainers, AgentSuffixExec, AgentSuffixExecCapture, ...`

Wire contract between AgentClient (API server) and the lab agent
(internal/labagent). Deliberately carries no Docker flags: the agent derives
every security-relevant option itself, so a compromised API server can only
ask for "start allowed image X".

A single container is addressed as AgentPathContainers + "/{id}" + suffix.

### `const AgentKindLab, AgentKindWarm, AgentKindValidation`

Container start kinds; they select the name prefix on the agent.

### `const AgentExecUser, AgentExecSetup`

Exec modes.

### `const AgentMaxExecTimeoutSec, AgentMaxCaptureBytes, AgentMaxRequestBytes`

Bounds the agent enforces on every request.

### `type AgentExecResponse`

AgentExecResponse carries raw bytes so binary output (tar bundles) survives JSON.

## codes.go

### `const CodeSessionExpired, CodeSessionCompletedAtDeadline, CodeSessionAlreadyEnded, ...`

Machine-readable error codes in the API error envelope ({"error", "code"}),
see httputil.WriteErrorCode. Stable snake_case; the frontend mirrors them in
frontend/lib/labs.ts (LAB_ERROR_CODES) — keep the two in sync.

## container.go

### `type DockerContainerService`

DockerContainerService implements ContainerRuntime via the Docker CLI —
used for VPS/Docker Compose deploys. See runtime_kubernetes.go for the
cluster-deploy implementation.

profiles is the operator-configured image -> ImageProfile mapping
(config.LabsImageProfiles resolved against main.go's profile catalog)
that decides each image's container config in buildRunArgs. An image
with no entry gets the zero-value (standard) profile: the platform's
normal --cap-drop ALL / no-new-privileges / no added capabilities
config.

routedValidation puts every validation sandbox on NoEgressNetwork (an interface and a default route, no
internet) instead of "none". Only first-party `mf verify` sets it: its labs teach networking tools.

### `func (DockerContainerService) WithRoutedValidation`

WithRoutedValidation makes validation sandboxes of every image routed but egress-less (see NoEgressNetwork).

### `type RuntimeLimits`

RuntimeLimits are the per-container resource caps every lab container gets
on top of --cpus/--memory (audit H-12). Zero PidsLimit falls back to
DefaultContainerPidsLimit; an ImageProfile.PidsLimit overrides it per image.

StorageQuota adds --storage-opt size=<ImageProfile.DiskGB>G to every
container. Needs overlay2 on XFS mounted with pquota; ProbeStorageQuota
verifies that once at startup (audit H2).

### `type NetworkPolicy`

NetworkPolicy decides how lab containers are networked (audit H-13).
Docker's inter-container-connectivity switch cannot be used on the shared
bridge because labproxy is itself a container on it, so isolation is done
with one network per session instead: the session container is the only
member besides labproxy.

PerSession gives every non-profile-networked container its own network
(named after the container) and attaches ProxyContainer to it.

Internal creates those networks with --internal: no egress at all.

ProxyContainer is the labproxy container joined to each session network.

### `func (DockerContainerService) SetHardening`

SetHardening applies resource limits and network policy. Separate from the
constructor so existing callers (coursegen) keep the default shared-bridge
behaviour.

### `func (DockerContainerService) StorageQuotaEnforced`

StorageQuotaEnforced reports whether containers get a disk quota (see RuntimeLimits.StorageQuota).

### `func NewDockerContainerService`

NewDockerContainerService returns a DockerContainerService backed by the
local Docker daemon. profiles maps an environment image to the
ImageProfile deciding its container config — see profile.go and
docs/labs.md "Nested Docker labs" before adding entries.

### `func (DockerContainerService) Classify`

Classify implements ContainerRuntime. This is the ONLY thing that decides
elevated container config — never the environment string's contents or
any instructor-authored field, since either would make lab content itself
the security boundary. An unmapped image returns the zero-value
(standard) ImageProfile.

### `func (DockerContainerService) Start`

Start provisions a new Docker container for the given lab session. See
ContainerRuntime.Start — readiness waiting and lab setup are the caller's,
not this method's.

### `func (DockerContainerService) StartWarm`

StartWarm provisions an unbound warm-pool sandbox. See ContainerRuntime.

### `func (DockerContainerService) StartValidation`

StartValidation provisions a validation/clean-room sandbox. See ContainerRuntime.

### `func (DockerContainerService) StartIsolatedValidation`

StartIsolatedValidation is StartValidation on Docker's "none" network: no
egress and no peers. Offline content verification runs here so a lab cannot
pass because the internet happened to be reachable. See IsolatedStarter.

### `func (DockerContainerService) buildRunArgs`

buildRunArgs is the pure "what flags does this container get" decision,
pulled out of startNamed so the profile-driven branch is unit-testable
without shelling out to a real Docker daemon — this is the single place
that decides whether a container is elevated, so it gets its own tests
asserting standard-profile output is untouched and each DockerMechanism
has exactly the documented flags (see docs/labs.md "Nested Docker labs").
--privileged is never emitted (audit H-11): a start that the scoped
capability set cannot satisfy fails closed instead of being retried with
every capability.

### `func (DockerContainerService) buildRunArgsNet`

buildRunArgsNet is buildRunArgs with an optional "none" network override.

--memory-swap == --memory disables swap; pids/ulimits bound fork bombs
and fd exhaustion. A read-only rootfs is NOT set: labs write freely
under their workdir. --storage-opt size is gated on
RuntimeLimits.StorageQuota because it needs an xfs/pquota host (see
docs/labs-audit.md).

No added capabilities at all — the preferred elevation mechanism
when the host has sysbox-runc installed.

Nested Docker-in-Docker: this container is treated as potentially
host-root (see docs/labs.md "Nested Docker labs" for the residual
risk this does NOT eliminate).

Verified interactively against mindforge/lab-docker (docker:*-
dind-rootless): SYS_ADMIN + /dev/fuse alone is NOT enough.
Rootless dockerd's startup calls newuidmap/newgidmap (setuid-
root helpers) to build its user-namespace UID/GID map — those
need real SETUID/SETGID capabilities, not just SYS_ADMIN, or
they fail with "operation not permitted" even though
--cap-drop ALL was already lifted for SYS_ADMIN. And
rootlesskit's default vpnkit network driver creates a tap
interface at startup, which needs /dev/net/tun — without it
dockerd never reaches a running state (fails in rootlesskit's
child setup, not a dockerd-level error). NET_ADMIN is separate
from all of that: it's not needed to start the nested dockerd,
only for the containers *it* then creates — libnetwork needs
it to configure a new container's veth/sysctls (e.g. disabling
IPv6 on eth0), and without it every `docker run` a student
issues inside the lab fails at that step, not at dockerd
startup.

### `const NoEgressNetwork`

NoEgressNetwork is the validation network for nested-runtime images (dockerd, kube-apiserver): they refuse to
boot without a default route, which Docker's "none" network lacks. It is a bridge with IP masquerading off, so a
sandbox has an interface and a route but its packets never leave the host with a routable source address.

### `func ensureNoEgressNetwork`

created concurrently

### `func storageOptSize`

storageOptSize is the --storage-opt value for profile's disk allowance.

### `func (DockerContainerService) ProbeStorageQuota`

ProbeStorageQuota creates (never starts) and removes a throwaway container
with a --storage-opt size limit. It fails when the Docker storage backend
cannot enforce quotas (not overlay2 on XFS with pquota), so the lab host
refuses to start instead of silently running containers with no disk cap.
image must already be an allowed lab image.

### `func (DockerContainerService) networkFor`

networkFor returns the network a container joins: the profile's own
network if set, else the per-session network when enabled, else the shared
bridge.

### `func (DockerContainerService) usesSessionNetwork`

usesSessionNetwork reports whether name's network is created per session.

### `func (DockerContainerService) sessionNetworkCreateArgs`

sessionNetworkCreateArgs / sessionNetworkConnectArgs are the pure argument
builders for the per-session network lifecycle.

### `func (DockerContainerService) startNamed`

startNamed provisions the named container. There is deliberately no
--privileged retry (audit H-11): if the scoped capability set cannot start
the container the error is returned as-is. Docker Desktop's proxied socket
drops the nested-docker device/capability combination, so nested labs are
unsupported there — run them on a real Docker Engine host (or sysbox).

### `func (DockerContainerService) start`

`docker run -d` prints the full 64-char ID and nothing else, but this
runs inside a fire-and-forget provisioning goroutine — a slice on a
short/garbled value would panic the whole API process rather than fail
one session. Validate instead of slicing blind.

### `func (DockerContainerService) removeNetwork`

removeNetwork best-effort removes a per-session network; the proxy is
disconnected first because a network with an attached endpoint cannot be
removed.

### `func (DockerContainerService) Kill`

Kill force-removes a container by ID.
With per-session networks enabled the container's own network (named after
the container) is removed too.

### `func (DockerContainerService) Pause`

Pause suspends a running container (SIGSTOP on the whole process tree via
the freezer cgroup), freeing CPU while keeping memory, disk and process
state intact. This is what lab.expire_sessions does to an idle session
instead of destroying it.

### `func (DockerContainerService) CPUPercent`

CPUPercent returns the container's current CPU use from `docker stats`
(100 = one core).

### `func (DockerContainerService) Unpause`

Unpause resumes a paused container.

### `func (DockerContainerService) Exec`

Exec runs a script inside the container as labuser. stdout and stderr are
captured separately and each bounded at MaxExecOutputBytes — see
boundedBuffer for why silently truncating beats erroring here.
exitCode is 0 on success; a process exit error yields the real exit code
without propagating an error value.

### `func (DockerContainerService) ExecStdin`

ExecStdin is Exec plus a piped stdin payload — see ContainerRuntime's doc
comment for why WriteFile uses this instead of embedding content in the
script string.

### `func (DockerContainerService) ExecSetup`

ExecSetup runs a lab's setup_script as the image's default user (no --user
override), matching the Kubernetes runtime. See ContainerRuntime.ExecSetup
for why this is a separate method from Exec rather than a flag on it.

### `func (DockerContainerService) ExecCapture`

ExecCapture runs script as labuser with a caller-chosen output cap (see
ContainerRuntime.ExecCapture). No `timeout` wrapper: the caller's ctx
bounds it. Trusted callers only.

### `type boundedBuffer`

boundedBuffer accumulates at most MaxExecOutputBytes and silently discards
the rest, appending a truncation marker when it does.

Discarding rather than erroring is deliberate: os/exec and the Kubernetes
SPDY executor both copy the child's output through this Writer, and a Write
that returns an error aborts that copy — which leaves the child blocked on
a full pipe until its `timeout` kills it, turning a large-output script
into a guaranteed 10-second stall. Absorbing everything and keeping only
the head lets the command finish immediately and still yields the part a
human would actually read.

### `func (DockerContainerService) IsRunning`

IsRunning reports whether the container is currently in the running state.

### `var dockerPSCreatedAtLayouts`

dockerPSCreatedAtLayouts are the layouts `docker ps --format {{.CreatedAt}}`
is known to emit: `T.Format("2006-01-02 15:04:05 -0700 MST")` — Go's
default time.Time string layout without the sub-second component most
builds omit, but a couple of nearby variants are included defensively
since the exact precision has drifted across Docker CLI versions. This is
NOT RFC3339 (no "T" separator, space before the zone) — parsing it as
RFC3339 (the previous code) always failed, silently zeroing CreatedAt to
the Go zero value on every container, which made every "is this container
too young to touch yet" guard in jobs/handlers/labs.go permanently false
(a zero-value timestamp is always "more than 2 minutes old").

### `func (DockerContainerService) List`

List returns every container (running or stopped) whose name starts with
namePrefix, for LabCleanupHandler's orphan scan.

Fail toward "just created" rather than "ancient": the only
consumer of CreatedAt is a young-container skip-removal guard,
so treating an unparseable timestamp as now() means this tick
leaves the container alone instead of risking removal of one
that's actually still mid-creation. It will be re-evaluated
(and, if genuinely orphaned, removed) on the next tick.

### `func runCmd`

runCmd runs a command and returns its stdout. Stderr is captured and folded
into the returned error so Docker's actual failure reason reaches the
application logs instead of a bare "exit status 1".

## container_test.go

### `func nestedDockerTestProfile`

nestedDockerTestProfile builds the "nested-docker" ImageProfile a real
deployment would assemble in main.go's profile catalog, with the given
DockerMechanism ("rootless-dind" or "sysbox-runc") standing in for what
today's tests passed as the nestedRuntime constructor argument.

### `func limitArgs`

limitArgs is the H-12 block every container gets right after --memory.

### `func TestBuildRunArgs_NonNestedImageUnchanged`

An image NOT mapped to any profile gets the platform's normal args,
regardless of nested-Docker being configured for other images.

### `func TestBuildRunArgs_NeverPrivileged`

The exact-args tests above and below already pin the absence of --privileged
for both real mechanisms; this covers the empty-mechanism profile they don't.

### `func TestBuildRunArgs_PerSessionNetwork`

Profile-networked (nested) images keep their own network.

## credential.go

### `const TTYDCredentialUser`

─── Per-session container credential (docs/labs.md "Proxy ↔ Container
Channel Security"; docs/debug-labs.md "Pre-existing problems" + §2
"Isolation") ────────────────────────────────────────────────────────────

Every Docker lab container shares the "mindforge-labs" bridge network, so
without a credential any container can open a WebSocket straight to
another session's ttyd on :7681 and get a shell — the proxy's own
session/IDOR checks are bypassed entirely because they never enter into
it. The fix: derive a per-session secret the container proves on connect.

TTYDCredentialUser is the ttyd basic-auth username. It carries no secrecy
of its own — DeriveContainerCredential's HMAC output is the only thing
that matters — a fixed, well-known username keeps entrypoint.sh and
labproxy from having to agree on anything except the derivation.

### `const ttydCredentialFile`

ttydCredentialFile is where the credential is written inside the
container, read back by lab-images/shared/entrypoint.sh before it starts
ttyd. It lives in labuser's own home (mode 600 via the umask the write
script sets), not the world-writable /home/labuser/work workdir a lab's
setup_script and the student's own shell both touch.

### `const CredentialWriteTimeoutSeconds`

CredentialWriteTimeoutSeconds bounds the docker/kubectl exec that delivers
the credential file — a plain `cat > file` from a few bytes of stdin,
generous headroom over what it could ever legitimately take.

### `const containerCredentialDomain`

DeriveContainerCredential computes the per-session container credential:
HMAC-SHA256(LAB_TOKEN_SECRET, sessionID), hex-encoded. Nothing about this
value is ever stored in the database or handed to the browser — both
sides (this process, writing it into the container at claim/start time,
and labproxy, presenting it on every upstream connection) independently
recompute it from the session ID and the shared secret. The same
derivation secures the IDE port in Phase 1 (docs/debug-labs.md §2): one
helper, reused for every per-container credentialed port a session opens.
containerCredentialDomain prefixes the HMAC input — must match the copy in
the other process (internal/labs/credential.go ↔ cmd/labproxy/proxy.go).

### `func DeriveContainerCredential`

Domain-separation prefix: the secret also signs auth JWTs and the
student can read their own credential inside the container, so the
HMAC input must never be able to coincide with a JWT signing input.

### `func writeTTYDCredential`

writeTTYDCredential delivers the session's derived credential into the
container as "user:pass" (ttyd's -c basic-auth format), for
entrypoint.sh to read once and pass to ttyd -c. Runs via the runtime's
ordinary ExecStdin (the container's own non-root user — labuser on
Docker, the image's default user on Kubernetes; see ContainerRuntime.
ExecStdin), not a privileged exec: labuser already owns its home
directory, and nothing about this file needs root to create.

Called from acquireSandbox at the single point BOTH provisioning paths
(cold Start and warm-pool claim) converge, so a warm container — created
long before any session exists to derive a credential from — gets one
the moment it is actually claimed, and a cold-started container gets one
before anything waits on its readiness. entrypoint.sh blocks ttyd from
starting at all until this file exists, so there is no window where the
container's shell is reachable without it.

### `const ideCredentialFile`

─── IDE (openvscode-server) connection token ───────────────────────────────

The debug lab's IDE port gets its own credential, derived with a DISTINCT
HMAC domain from the ttyd one so that leaking one (the student can read
both files inside their own container) never yields the other, and neither
can be replayed as the other. Written raw (no "user:") because
openvscode-server's --connection-token-file takes the bare token.

### `const ideCredentialDomain`

ideCredentialDomain must match cmd/labproxy/proxy.go's copy.

### `func DeriveIDECredential`

DeriveIDECredential is HMAC-SHA256(secret, ideCredentialDomain+sessionID),
hex. labproxy recomputes it and injects it on requests to the session's
ide_port only; the browser never sees it.

### `func writeContainerCredentials`

writeContainerCredentials writes every per-session credential (ttyd + IDE)
at the single points where a container becomes bound to a session (warm
claim, cold start, reset replacement). Images that don't read the IDE file
simply ignore it.

## credential_test.go

### `func TestDeriveContainerCredential_KnownVector`

TestDeriveContainerCredential_KnownVector pins the exact algorithm
against an independently computed value (Python hmac/hashlib) — the
identical vector cmd/labproxy/proxy_test.go pins its duplicated
implementation against, so the two can never silently drift apart.

### `type fakeExecRuntime`

fakeExecRuntime is a minimal ContainerRuntime stub for exercising
writeTTYDCredential's script/error plumbing without a real Docker/k8s
daemon — it records the script and stdin it was asked to run and returns
canned results.

### `func TestWriteTTYDCredential_Success`

TestWriteTTYDCredential_Success asserts the delivered payload is exactly
"user:derivedHex" — the format both ttyd's -c flag and
deriveContainerCredential's HTTP Basic Auth header on the labproxy side
expect — and that it is piped via stdin (never embedded in the script
string, so it can never leak into a process listing or shell history).

### `func TestWriteTTYDCredential_NonZeroExit`

TestWriteTTYDCredential_NonZeroExit asserts a failed write surfaces as an
error carrying the container's stderr rather than being swallowed —
acquireSandbox treats this the same as a spoiled container.

## errors.go

### `var ErrNotFound, ErrForbidden, ErrSessionActive, ...`

ErrNotFound is returned when a lab, session, or task does not exist or is
not visible to the caller's org.

ErrForbidden is returned when the caller does not own the requested session.

ErrSessionActive is returned when a user already has an active
(provisioning, running, or paused) session for the requested lab.

ErrCapacityReached is returned when the org's max_concurrent_sessions cap
has been reached and no new session can be provisioned.

ErrFreePoolFull is returned when the free-tier hosted-session pool is at
LABS_FREE_POOL_MAX_CONCURRENT; the caller should retry after a wait.

ErrStatsUnsupported is returned by a ContainerRuntime that cannot report
per-sandbox CPU (Kubernetes without a metrics API). The abuse monitor
skips such runtimes.

ErrUnschedulable is returned by a runtime when the cluster has no room
for a validation sandbox (Kubernetes PodScheduled=False/Unschedulable for
longer than the configured grace). It is a capacity condition, not a
fault of the work being validated: callers defer and retry later.

ErrUserHasActiveSession is returned when a user tries to start a session
for a lab while a session for a *different* lab is still active. A user
may only have one lab running at a time; starting the same lab again
resumes the existing session instead of hitting this error.

ErrSessionNotRunning is returned when an action (verify, hint, etc.)
requires the session to be in the running state.

ErrSessionTerminal is returned when an action is attempted on a session
that is in a terminal state (completed, expired, failed, terminated_abuse).

ErrSessionExpired is returned when a session's hard expires_at deadline
has passed but the reaper has not closed it out yet. Checked at request
time by every session-touching path so the wall-clock cap is real,
rather than "real within one cron tick".

ErrPauseUnsupported is returned by a ContainerRuntime whose backing
technology has no pause primitive (Kubernetes Pods). Callers treat it
as "leave the sandbox running", never as a failure.

ErrResetFailed is returned when a staged reset could not bring up a
replacement container. The session is closed out rather than left
pointing at a container that no longer exists.

ErrLabTypeUnsupported is returned when an endpoint is called for a lab
type it does not apply to (e.g. /run or /submit on a code lab, which
grades per task through the editor instead).

ErrContentTooLarge is returned when a file write exceeds
MaxWriteFileBytes.

ErrNoRunScript is returned when POST /sessions/:id/run is called for a
lab that has no run_script authored.

ErrLabNotPublished is returned when a student tries to start a session for
a lab that has no published version.

ErrMaxResetsReached is returned when reset_count has reached the lab's
max_resets limit.

ErrTaskAlreadyPassed is returned when verify is called on a task that the
session has already passed.

ErrMaxHintsReached is returned when hints_used has reached MaxHintsPerTask
for the given task completion record.

ErrTaskNotOptional is returned when skip is called on a task that is not
marked is_optional.

ErrRateLimited is returned when verify is called within VerifyRateLimitSeconds
of the previous attempt on the same task.

ErrSnippetQuotaExceeded is returned when a user has used their daily
allowance of standalone snippet runs (POST /api/labs/run).

ErrExecutorUnavailable is returned when the Piston code runner is not
configured (PISTON_URL not set in env). Verify degrades gracefully — the
endpoint returns 503 so the frontend can show a clear message.

ErrInvalidPath is returned when a file-ops request path is empty,
absolute, or attempts to traverse outside the lab container's workdir.

ErrImageNotAllowed is returned when a lab's environment image is not in
the requesting org's lab_org_config.allowed_images. An image whose
ImageProfile.RequiresOrgAllowlist is true (see ContainerRuntime.
Classify — nested-Docker images today) is NEVER a platform default and
always requires an explicit allowlist entry, even for an org whose
allowed_images is otherwise empty (empty historically meant "no
restriction" for ordinary images — it must not also mean "elevated
images allowed").

ErrLabProvisioningUnstable is returned when a lab has failed to
provision ProvisionFailureCircuitBreakerThreshold times within
ProvisionFailureCircuitBreakerWindow — a broken image or setup_script
otherwise lets every retry burn another doomed container on the Docker
host ("bombing" it) until an instructor fixes the lab. StartSession
refuses new sessions for the lab until the window rolls off.

ErrAICircuitOpen is returned by any AI endpoint (currently: hints)
while the shared Redis-backed circuit breaker is open — see
AICircuitFailureThreshold's doc comment and docs/labs.md "Runaway AI
retry storms".

ErrAIUnavailable is returned when the configured ai.LLMProvider is not
available (LLM_PROVIDER=disabled or missing API key) or a single
completion call failed. Hints degrade to a clear error rather than a
silently empty response.

ErrPlanQuotaExceeded is returned when an individual account (see
entitlements.Service.ResolveAccount) is at its pricing tier's
lab_sessions_concurrent or lab_hours limit. Org accounts are unaffected
— see docs/entitlements.md §1.1, lab quotas are an individual-plan
concept only, orgs keep their existing org_lab_config caps.

ErrBundleStoreUnavailable is returned when a lab-kind session needs a
bundle but no private object store is configured (MinIO unset).

ErrBundleCorrupt is returned when a downloaded bundle's sha256 does not
match the value recorded in lab_build_variants.

ErrKindLabNotBuilt is returned when a lab whose lab_type has a
registered kind has no build/variants to run.

ErrGradeBusy is returned when the clean-room grader is at capacity.

ErrGradeTimeout is returned when a Check exceeds its grading deadline.

ErrGradeInterrupted is returned when a Check's context is canceled mid-run.

ErrMaxWriteupReviewsReached is returned past MaxWriteupReviewsPerSession.

ErrNoDebrief is returned when a debrief is requested before completion.

ErrMissionUIDisabled is returned by the mission endpoints (start,
activity) for a session that does not run in mission mode: a lab without
a kind, or an org on the old debug UI.

ErrMissionNotStarted is returned when activity is reported before the
student pressed Start on the briefing.

ErrInvalidActivity is returned for a malformed activity batch.

ErrInvalidDebugUI is returned for a debug_ui value other than DebugUIModes.

### `type RateLimitedError`

RateLimitedError is ErrRateLimited plus how long until the caller may
retry, read from the limiter key's remaining TTL. writeDomainError turns it
into a Retry-After header. errors.Is(err, ErrRateLimited) still holds.

### `var ErrHintNotSupported`

ErrHintNotSupported is returned when a hint is requested for a task graded
by a written review (grader=writeup_review): there is nothing to hint at.

### `var ErrSessionCompletedAtDeadline`

ErrSessionCompletedAtDeadline is returned instead of ErrSessionExpired when a
request notices the hard deadline and the session closed as 'completed'
(its required tasks had passed under CompleteOnFinish). The lab succeeded;
only the time is up, so clients route to the result/debrief page.

## free_pool_db_test.go

### `func TestStartSession_FreePoolCap`

With the free pool full, a free-tier user starting a NEW session is turned
away, but one with an existing active session for the lab resumes it.

## handler.go

### `type Handler`

Handler exposes the labs domain over HTTP.

### `func (Handler) Service`

Service exposes the wired *Service so other domains can reuse it instead
of building a second one — library.Service's "try" endpoint reuses this to
call StartSession with is_test=true, the same path an instructor's own
"test my lab" button already goes through.

### `func (Handler) Repo`

Repo exposes the wired *Repo so other domains needing read access to labs
(library.Service's Attach eligibility check, list/preview) reuse the same
stateless query surface instead of duplicating SQL.

### `func NewHandler`

NewHandler builds the labs HTTP handler from wired dependencies.

### `var domainErrors`

─── Shared helpers ───────────────────────────────────────────────────────────

domainErrors maps labs domain errors to HTTP responses.

### `var writeDomainError`

finalizeTaskPass already handles the common idempotent-retry case
inline (returns Passed:true with the cached attempt count); reaching
here is the rarer concurrent-duplicate-pass race. Still succeeded
from the caller's point of view — the task IS passed — so 200 with
an explicit shape rather than an empty object the client can't use.

### `top of file`

decodeJSON deserialises the request body into dst, writing 400 on failure.

## handler_admin_usage.go

### `const maxUsageWindowDays, defaultUsageWindowDays, defaultUsageStudentLimit, ...`

maxUsageWindowDays / defaultUsageWindowDays / defaultUsageStudentLimit
bound the ?days= and ?limit= query params on HandleGetLabUsage — an org
admin can widen the window or the student list, but not to something that
turns this into an unbounded full-table scan.

### `type labUsageResponse`

labUsageResponse is the payload for GET /api/admin/labs/usage: the same
container_seconds usage window sliced three ways — org total (+ per-lab
breakdown), per-course, and per-student — so an admin can answer "who or
what is burning compute" at whichever grain the question is actually
about.

### `func (Handler) HandleGetLabUsage`

HandleGetLabUsage returns org/course/student lab compute usage for the
caller's org over a trailing window.

	GET /api/admin/labs/usage?days=30&student_limit=50

## handler_admin_warmpool.go

### `type warmPoolMatrixRow`

warmPoolMatrixRow is one image's row in the admin warm-pool metrics matrix:
current pool state and measured warm-start latency, alongside the exact
signal snapshot and resulting target the most recent reconciler tick
computed.

### `func (Handler) HandleListWarmPools`

HandleListWarmPools returns the metrics matrix for every warm-pool-eligible
IMAGE on the platform (platform staff only): pool state, measured warm-start latency, and
the raw signal inputs + target + reasoning from the most recent reconciler
tick.

Read-only by design. The pool is one shared platform resource — the same
mindforge/lab-k8s containers back every tenant's k8s labs — so there is no
per-org write that could be correct here; sizing is either automatic (the
normal case) or an operator's LABS_WARM_POOL_OVERRIDES. The target + reason
columns answer "is the platform holding sandboxes ready, and if not, why".

## handler_files.go

### `func (Handler) HandleListFiles`

HandleListFiles returns every file/directory under the session's workdir.

	GET /api/labs/sessions/{sessionID}/files

Response: {"data": [{"path": "deployment.yaml", "type": "file"}, ...]}

### `func (Handler) HandleReadFile`

HandleReadFile returns the content of one file.

	GET /api/labs/sessions/{sessionID}/files/read?path=deployment.yaml

Response: {"data": {"content": "..."}}

### `func (Handler) HandleWriteFile`

HandleWriteFile creates or overwrites a file.

	PUT /api/labs/sessions/{sessionID}/files
	Body: {"path": "deployment.yaml", "content": "..."}

Response: {"data": {"ok": true}}

Bound the request body before it's ever decoded — WriteFile itself
rejects content over MaxWriteFileBytes too, but that check only runs
after json.Decoder has already buffered the whole body into memory.
The +1KB headroom covers the {"path":...,"content":...} JSON envelope
around the content itself.

### `func (Handler) HandleCreateDirectory`

HandleCreateDirectory creates an empty directory.

	POST /api/labs/sessions/{sessionID}/files/mkdir
	Body: {"path": "manifests"}

Response: {"data": {"ok": true}}

### `func (Handler) HandleRenameFile`

HandleRenameFile moves/renames a file.

	POST /api/labs/sessions/{sessionID}/files/rename
	Body: {"from": "old.yaml", "to": "new.yaml"}

Response: {"data": {"ok": true}}

### `func (Handler) HandleDeleteFile`

HandleDeleteFile removes a file.

	DELETE /api/labs/sessions/{sessionID}/files?path=deployment.yaml

Response: {"data": {"ok": true}}

### `func (Handler) HandleValidateFile`

HandleValidateFile runs `kubectl apply --dry-run=server` against a
manifest already in the workdir.

	POST /api/labs/sessions/{sessionID}/files/validate
	Body: {"path": "deployment.yaml"}

Response: {"data": {"valid": bool, "stdout": "...", "stderr": "..."}}

### `func (Handler) HandleGetResources`

HandleGetResources runs a broad `kubectl get -A -o json` and returns the
raw result — refresh-on-demand only, no watch/stream.

	GET /api/labs/sessions/{sessionID}/resources

Response: {"data": <raw kubectl List JSON as returned by the apiserver>}

## handler_kind.go

### `func (Handler) HandleCatalog`

HandleCatalog serves GET /api/labs/catalog?kind=&stack=&category=&difficulty=&q=
— published, org-visible labs carrying catalog tags, with the caller's best
status. Generic across lab types (kind filters lab_type). q (at most 100
characters, 400 above) matches the title or a skill, case-insensitive.

### `func (Handler) HandleDebrief`

HandleDebrief serves GET /api/labs/sessions/{sessionID}/debrief (completed
sessions only; IDOR via GetSession(userID)).

### `func (Handler) HandleWriteupReview`

HandleWriteupReview serves POST /api/labs/sessions/{sessionID}/writeup-review.

## handler_mission.go

### `func (Handler) HandleStartMission`

HandleStartMission serves POST /api/labs/sessions/{sessionID}/mission/start.

### `func (Handler) HandleRecordActivity`

HandleRecordActivity serves POST /api/labs/sessions/{sessionID}/activity.

### `func (Handler) HandleGetActivity`

HandleGetActivity serves GET /api/labs/sessions/{sessionID}/activity — what
was recorded about the caller's own session.

### `func (Handler) HandleAdminActivity`

HandleAdminActivity serves GET /api/admin/labs/sessions/{sessionID}/activity
(admin.manage_org) — the same summary for any session of the caller's org.

### `type labSettingsResponse`

labSettingsResponse is the org's lab interface settings.

### `func (Handler) HandleGetLabSettings`

HandleGetLabSettings serves GET /api/admin/labs/settings (admin.manage_org).

### `func (Handler) HandleSetLabSettings`

HandleSetLabSettings serves PATCH /api/admin/labs/settings (admin.manage_org).

## handler_platform_economics.go

### `const economicsWindowDays`

economicsWindowDays is the trailing window every lab-economics figure covers.

### `type LabEconomics`

LabEconomics is the platform-wide unit-economics rollup for hosted labs.
Money is in paise. CostPerLabHourPaise and CostPerActiveLearnerPaise are 0
when there is no usage to divide by.

StartLatencyP95Seconds is p95 of started_at to running_at for hosted
sessions. QueueRejections counts starts turned away by the free-pool
cap; QueueWaitP95Seconds is p95 of first rejection to the start that
finally succeeded, over learners who were queued at all.

### `const queueRejoinWindow`

queueRejoinWindow joins a rejection to the start it led to: a start within
this long after the user's rejection counts as the same wait.

### `func (Repo) PlatformEconomics`

PlatformEconomics computes the rollup over the trailing economicsWindowDays,
across every org. hostMonthlyCostPaise is the operator-declared fixed host
cost; the window is one month, so it is the numerator of both cost figures.

Peak concurrency: sweep +1 at each start and -1 at each end, ordered so
an end at the same instant as a start frees its slot first.

### `func (Handler) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the super-admin lab unit-economics endpoint.
Platform-wide (cross-org) data, so it is gated on the platform role like
every other platform-economics route, not an org permission.

## handler_sandbox.go

### `func (Handler) HandleListPorts`

HandleListPorts returns the TCP ports currently listening inside the
session's container (sandbox workspace port list / preview picker).

	GET /api/labs/sessions/{sessionID}/ports

### `func (Handler) HandleRunScript`

HandleRunScript executes the lab's student-visible run_script (sample
tests) inside the session container. Unscored, rate-limited.

	POST /api/labs/sessions/{sessionID}/run

### `func (Handler) HandleSubmitAll`

HandleSubmitAll runs every task's hidden verification script in one batch
and returns per-task pass/fail plus the resulting score/completion state.

	POST /api/labs/sessions/{sessionID}/submit

## handler_session.go

### `type studentTaskView`

─── Student-safe view types ─────────────────────────────────────────────────

studentTaskView strips secrets (verification_script, hint_context,
explanation_context) from a TaskSnapshot before sending it to students.

Grader is "script" (Check button) or "writeup_review" (submitted for
review, no hints) — lets the UI treat a write-up task differently.

### `func newStudentTaskView`

newStudentTaskView projects a TaskSnapshot to its student-safe view.

### `type labStudentResponse`

labStudentResponse is the shape returned by HandleGetLab.

Language is the authoritative language for "code" type labs; nil for
other lab types. The frontend locks its editor/dropdown to this value
instead of letting the student pick a language independent of what the
task's verification script actually expects.

Layout selects the student workspace arrangement: "split" or "console".
See LabDefinition.WorkspaceLayout.

PreviewPort is the container port of the lab's running app; 0 = the
workspace shows no live preview pane. See LabDefinition.PreviewPort.

HasRunScript tells the workspace whether to show a Run button (sandbox
labs). The script body itself never crosses the wire — students only
ever see its output via POST /sessions/:id/run.

HasCluster tells the workspace whether this lab's environment image
bundles kubectl/a cluster (see hasKubectl) — gates the Resources tab
and the file editor's Validate button, both meaningless on a plain
container. The environment image string itself is never exposed to
students (see LabDefinition.Environment), only this derived boolean.

### `func newLabStudentResponse`

newLabStudentResponse builds the student-safe lab view shared by
HandleGetLab and HandleGetLabByModule.

### `func BuildStudentPreview`

BuildStudentPreview returns the same student-safe lab projection
(labStudentResponse + studentTaskView) that HandleGetLab/HandleGetLabByModule
serve, for library.Service's GET /api/library/lab/{id}/preview — a lab
looks identical whether reached through a course placement or the library
picker. tasks may be nil/empty (unpublished lab, or a playground lab with
no tasks by design).

### `func (Handler) requireLabAccess`

─── Handlers ────────────────────────────────────────────────────────────────

requireLabAccess writes a 403/500 and returns false unless the caller may
open lab (see Repo.CanAccessLab).

### `func (Handler) requireModuleUnlocked`

requireModuleUnlocked applies the course's enforce_sequential gate to the
module placing lab: the caller's module_id, or for a course lab started
without one, the lab's own placement. Enrollment is already settled by
CanAccessLab, so only a lock verdict blocks here.

### `func (Handler) HandleGetLab`

HandleGetLab returns lab metadata and a student-safe task list.

	GET /api/labs/{labID}

Looks the lab up with GetLabForPlacement so a learner's session and result
pages can load a platform lab owned by another org; CanAccessLab (enrollment,
path, project or courses.edit/labauthor.compose in the caller's org) still
gates the read. The response is the student-safe projection, never authoring data.

A session is pinned to the task version it started on; its pages ask for that
version so a later republish does not orphan the session's completions.

### `func (Handler) HandleGetLabByModule`

HandleGetLabByModule returns the published lab linked to a course module.

	GET /api/modules/{moduleID}/lab

### `func (Handler) HandleStartSession`

HandleStartSession starts (or resumes) a lab session for the authenticated user.

	POST /api/labs/{labID}/sessions

Idempotency-Key is optional and passed through verbatim — StartSession only
treats it as a cache hit while the cached session is still non-terminal
(see StartSession's own doc comment). No default key is synthesized here:
a synthesized userID-labID key previously meant ANY repeat start click
within 10 minutes of a session ending would resurrect the dead, terminal
session instead of starting a fresh one. Real double-submit protection
against a still-active session is already handled by StartSession's
active-session lookup and the DB's own unique index — the header exists
for genuine client-retry idempotency, not as an implicit key.

Body is optional — ModuleLabClient sends {"module_id"} when launching
from a course placement; the standalone /labs/[labId] page and library
"try" sends no body at all.

Confirm this module placement actually links to the lab the caller
is starting — rejects a mismatched/stale module_id instead of
silently recording a session against the wrong placement.

### `func (Handler) HandleListActiveSessions`

HandleListActiveSessions returns the authenticated user's currently active
lab sessions (provisioning/running/paused) across all labs.

	GET /api/labs/sessions/active

### `func (Handler) HandleGetSession`

HandleGetSession returns a session and its task completion records.

	GET /api/labs/sessions/{sessionID}

Pluggable lab kinds contribute their own student-safe workspace block
(e.g. "debug": {brief, ide_port, app_ports}) keyed by kind name — only
once the container is up, and never root cause/fix/rubric/bundles.

The org's workspace mode is resolved here, server-side, so the
client never has to guess which debug workspace to mount.

### `func (Handler) HandleSessionEvents`

HandleSessionEvents streams Server-Sent Events for container readiness.

	GET /api/labs/sessions/{sessionID}/events

IDOR check: ensure the session belongs to this user.

### `func (Handler) HandleMintWSToken`

HandleMintWSToken issues a short-lived JWT for the in-browser terminal WebSocket.

	POST /api/labs/sessions/{sessionID}/ws-token

### `func (Handler) HandleVerifyTask`

HandleVerifyTask runs the task's verification harness and records the
result. Code-type labs run the student's submitted code through Piston,
executed under the lab's own `language` column — never a client-supplied
value, since that previously let a stale/mismatched frontend language
setting run a task's verification script under the wrong interpreter.
Terminal/guided/playground labs run the verification script inside the
session's Docker container and ignore the request body entirely.

	POST /api/labs/sessions/{sessionID}/tasks/{taskID}/verify

code is only required for code-type labs — look up the lab type via the
session before enforcing that. IDOR is enforced by GetSession itself
(user_id must match the caller).

### `func (Handler) HandleHint`

HandleHint serves the generic lab hint endpoint (docs/labs.md "AI
Integration" § Hint System). IDOR is enforced inside Service.RequestHint
via GetSession(sessionID, userID) — same as every other session-scoped
handler in this file.

### `func (Handler) HandleResetSession`

HandleResetSession clears all task completions and zeroes the score,
consuming one of the session's allowed resets.

	POST /api/labs/sessions/{sessionID}/reset

### `func (Handler) HandleEndSession`

HandleEndSession terminates an active session and resolves its final status.

	POST /api/labs/sessions/{sessionID}/end

## hint.go

### `type redisClient`

redisClient is the small slice of *redis.Client the AI circuit breaker
needs — extracted so aiCircuitOpen/recordAIFailure/recordAISuccess are
unit-testable against a fake without a live Redis (see hint_test.go).
*redis.Client satisfies this structurally; Service.rdb is passed as-is.

### `type HintResult`

─── Generic lab hint endpoint (docs/labs.md "AI Integration" § Hint System;
docs/debug-labs.md "Genuinely new" #5 — documented as labs Phase 3 but
never built until now) ────────────────────────────────────────────────────

HintResult is the payload returned to the caller after a hint request.

HintPenaltyPct is the lab's configured penalty (0 = hints free) — the
frontend shows this as a warning before the student confirms revealing
a hint (docs/debug-labs.md frontend requirement). The score-side
effect is applied where it already lived before this endpoint existed:
MarkTaskPassed reads hints_used at pass time (finalizeTaskPass) and
computes points*max(0, 1-hints_used*pct/100) — this endpoint only
needs to increment hints_used correctly, never touch scoring itself.

### `func hintCacheKey`

hintCacheKey mirrors docs/labs.md exactly: sha256(session_id + task_id +
hint_level). Scoped to session (not user), so a hint generated from one
attempt's terminal state is never replayed against a later attempt of the
same lab — see that section's own reasoning.

### `const hintSystemPrompt`

hintSystemPrompt instructs the model to behave like a lab TA giving a
nudge, never the answer — the same rule for every level; only how much of
a nudge escalates.

### `func buildHintUserPrompt`

buildHintUserPrompt assembles the student-specific context. Terminal/
grader output would strengthen this (docs/debug-labs.md's stated design),
but no PTY ring buffer exists yet to source it from (see docs/labs.md
"Terminal history source" — that capture lives in labproxy's terminal
relay, not yet built) — this deliberately uses only what is genuinely
available today: the task's own authored content and the attempt count.

### `const aiCircuitOpenKey, aiCircuitFailureKey`

aiCircuitOpenKey/FailureKey are process-independent (Redis-backed) so
every API replica shares one breaker state — see AICircuitFailureThreshold.

### `func aiCircuitOpen`

aiCircuitOpen reports whether the shared AI circuit breaker is currently
open. Fails OPEN on a Redis error (treats the breaker as closed) — a Redis
outage must not additionally take down every AI feature on top of
whatever else it's already breaking; the provider call itself still has
its own error handling if it also happens to be unavailable.

### `func recordAIFailure`

recordAIFailure increments the shared consecutive-failure counter (reset
by recordAISuccess) and opens the circuit once AICircuitFailureThreshold
is reached within AICircuitFailureWindow.

### `func recordAISuccess`

recordAISuccess resets the consecutive-failure counter — only CONSECUTIVE
failures within the window should ever trip the breaker.

### `func (Service) RequestHint`

RequestHint serves one Socratic hint for (sessionID, taskID), auto-
advancing the level (1 -> 2 -> 3) each call:

 1. IDOR + liveness (GetSession scopes to userID; requireSessionLive also
    ticks the idle heartbeat, same as every other session-touching call).
 2. Per-(session,task) rate limit collapses accidental double-submits
    before any DB/AI work — the same role VerifyTask's own rate limit
    plays, and the reason no row lock is needed around the read-then-
    increment below (see this function's inline comments).
 3. hints_used >= MaxHintsPerTask -> ErrMaxHintsReached (the 3rd hint
    already given IS the max; the frontend keeps showing it — see
    hint-drawer.tsx — this just refuses a 4th generation).
 4. cache_key = sha256(session+task+level); a cache hit skips the AI call
    entirely ("AI called once" — docs/labs.md "AI Integration").
 5. On a miss: the shared circuit breaker gates the call; a real Claude
    failure counts against it and returns ErrAIUnavailable WITHOUT
    incrementing hints_used, so a flaky provider never burns a student's
    hint budget for nothing.
 6. Only once content exists (cache hit or a fresh, successfully stored
    generation) does hints_used advance — matching the "attempts" counter
    precedent (VerifyTask) of counting real, completed requests only.

Client idempotency key: a replayed request (double-click, retry) returns
the original result instead of consuming another level. Checked before
the rate limit so a legitimate replay is never a 429.

Authored level-1 hint: free, cannot leak, no AI call.

### `func (Service) generateHint`

generateHint calls the AI provider (gated by the circuit breaker),
persists the result via INSERT ... ON CONFLICT DO NOTHING, and re-reads
the cache to return whichever row actually won — its own generation, or a
concurrent request's that landed first on the same cache key.

Leak filter: output reproducing a reference-fix line is regenerated
once, then replaced by the authored fallback.

Re-read rather than trusting the local `content`: a concurrent request
for the exact same cache key may have won the INSERT — reading back
guarantees every caller for this (session, task, level) converges on
the one persisted response, never two different hints for "level 2".

## hint_context.go

### `const TerminalHistoryKeyPrefix, terminalTailBytes, HintIdempotencyTTL, ...`

─── Hint context: terminal history, lab-kind ground truth, leak filter ─────

TerminalHistoryKeyPrefix is the Redis list labproxy's terminal relay
writes recent PTY output chunks to (newest first), keyed by session id.
Must match cmd/labproxy/termhistory.go.

terminalTailBytes is how much cleaned terminal history feeds a prompt.

HintIdempotencyTTL is how long a client Idempotency-Key's result is
replayed, so a double-submit can never burn two hint levels.

minLeakLineLen ignores trivial added lines ("}", "return") when
checking AI output against the reference fix.

### `func (Service) terminalTail`

terminalTail returns the last ~4 KB of the session's terminal output,
ANSI-stripped. "" when none/unavailable. Untrusted student content.

list is newest-first

### `type hintExtra`

hintExtra is the extra context/guards a hint generation carries.

Context is appended to the user prompt (already delimited/labeled).

LeakLines are normalized reference-fix lines the output must not
reproduce; empty disables the filter.

Fallback replaces output that still leaks after one regeneration.

### `func normalizeLine`

normalizeLine lowercases and collapses whitespace for leak comparison.

### `func addedLines`

addedLines extracts normalized, non-trivial lines a unified diff adds.

### `func leaksFix`

leaksFix reports whether output contains any of the reference-fix lines.

### `func (Service) buildHintExtra`

buildHintExtra assembles the extra prompt context for a hint. For every lab
it includes the terminal-history tail (untrusted). For a lab kind it adds
the ground-truth root cause, authored ladder, the student's git diff vs
baseline (≤ 8 KB) and the last grader output, plus the leak filter inputs.
staticHint is non-empty when the level is served from the authored ladder
with no AI call (level 1 of a lab kind).

## hint_test.go

### `func TestHintCacheKey_Format`

─── hintCacheKey ────────────────────────────────────────────────────────────

sha256("session-1task-11") hex

### `func TestBuildHintUserPrompt_IncludesContextAndNeverLeaksScript`

─── buildHintUserPrompt ─────────────────────────────────────────────────────

### `type fakeRedis`

─── AI circuit breaker (docs/labs.md "Runaway AI retry storms") ────────────

fakeRedis is a minimal in-memory stand-in for the 5 redisClient methods
the circuit breaker uses — no real Redis needed to test the breaker's
pure state-transition logic.

### `func TestAICircuitBreaker_OpensAfterThreshold`

Nth failure trips it

### `func TestAICircuitBreaker_SuccessResetsFailureCount`

resets the consecutive counter

### `func TestPenalizedPoints`

─── penalizedPoints ─────────────────────────────────────────────────────────

no hints, no penalty

authored default: hints are free

floors at zero, never negative

## mission.go

### `const DebugUIOld, DebugUINew`

─── Mission mode for composed (debug) labs ──────────────────────────────────

An org picks which workspace its debug labs render through
org_settings.labs.debug_ui. "old" (the default — an absent key, an empty
value or anything unrecognised) is the side-panel workspace and changes
nothing about a session. "new" is the mission workspace: a briefing the
student starts (the clock runs from Start, not from provisioning) and
integrity signals the browser reports for the result page. Everything
mission-specific is gated through missionOn so the two modes never mix.

### `var DebugUIModes`

DebugUIModes lists the values org_settings.labs.debug_ui accepts.

### `func resolveDebugUI`

resolveDebugUI maps the stored debug_ui value to a mode, defaulting to old.

### `func missionOn`

missionOn reports whether a session runs in mission mode: only composed
(kind) labs of an org on the new UI.

### `const ActivityTabAway, ActivityPaste, ActivityFileOpen`

Activity event types the browser may report (lab_activity_events.event_type).

### `const ActivityMaxBatch, ActivityMaxPerSession, ActivityMaxDetail, ...`

ActivityMaxBatch bounds events per POST; the client flushes in batches.

ActivityMaxPerSession caps stored events per session so a noisy or
hostile client cannot grow the table without bound.

ActivityMaxDetail bounds a file path, in characters.

ActivityMaxValue bounds an event's value: 24h in ms for tab_away, and a
character count for paste.

ActivityPostCooldown is the minimum gap between two activity POSTs of one session.

ActivityRecentLimit is how many latest events a summary carries.

ActivityFilesLimit is how many distinct opened files a summary lists.

### `type ActivityEventInput`

ActivityEventInput is one event as reported by the browser.

### `type ActivityEvent`

ActivityEvent is a stored event.

### `type ActivityFile`

ActivityFile is a workspace file the student opened and how often.

### `type ActivitySummary`

ActivitySummary is what the result page shows about a mission session.

### `func normalizeActivity`

normalizeActivity validates one reported batch and returns the rows to store:
unknown types are rejected, details are kept only where they mean something
(a file path), and values are clamped.

### `func (Service) missionContext`

missionContext loads a session the caller owns plus whether it runs in
mission mode, for the endpoints that only make sense there.

### `func (Service) requireMission`

requireMission returns ErrMissionUIDisabled unless the session's lab is a
composed kind and its org is on the new debug UI.

### `func (Service) DebugUIFor`

DebugUIFor is the workspace mode (DebugUIOld/DebugUINew) the org's debug labs render.

### `func (Service) StartMission`

StartMission starts the mission clock (POST /sessions/{id}/mission/start):
the session keeps its full time budget but counts it from now, not from when
provisioning began. Idempotent — an already started session is returned as is.

### `func (Service) RecordActivity`

RecordActivity stores one batch of browser-reported integrity events
(POST /sessions/{id}/activity). Only a started mission records anything.

### `func (Service) GetActivity`

GetActivity returns the activity summary of the caller's own session.

### `func (Service) GetOrgActivity`

GetOrgActivity returns the activity summary of any session of orgID, for org
admins reviewing a candidate's attempt.

### `func (Service) SetDebugUI`

SetDebugUI saves the org's debug workspace mode (admin settings).

## mission_ide.go

### `const missionIDESettings`

missionIDESettings is merged into the workspace settings for mission-mode
sessions: a dense editor (no activity bar, minimap, breadcrumbs, status bar or
layout chrome) and a read-only incident evidence folder. The path pattern
matches mf-build's EVIDENCE_DIR; the ticket stays read-only too. Sessions of
orgs on the old debug UI never get this, so their IDE is unchanged.

These go in the workspace's .vscode/settings.json, not the IDE's user settings:
the web client keeps user settings in the browser (IndexedDB) and ignores the
server's User/settings.json. Only window/resource-scoped keys apply here, so the
application-scoped window.* chrome settings are left out.

### `const ideWorkspaceSettingsPath`

ideWorkspaceSettingsPath is the workspace settings file mf-build writes (docs.py
_vscode); the IDE re-reads it on change, so this works after the IDE has booted.

### `const mergeIDESettingsScript`

mergeIDESettingsScript merges the JSON on stdin into the workspace settings.

### `func (Service) applyMissionIDESettings`

applyMissionIDESettings writes the mission editor settings into the container's workspace settings.

## models.go

### `const MaxConcurrentSessionsDefault, MaxSessionDurationDefault, MaxHintsPerTask, ...`

─── Platform constants ───────────────────────────────────────────────────────

minutes

DefaultVerifyTimeoutSeconds is the verification exec cap when a task
sets no verify_timeout_seconds; MaxVerifyTimeoutSeconds is the ceiling
for a task that does (a verifier that pushes and waits for CI).

verifyExecGraceSeconds is added to the exec cap for the context
backstop deadline.

HintRateLimitSeconds bounds how often a single (session, task) can
request a hint — same SetNX-based collapse VerifyRateLimitSeconds
uses, so a double-click can't burn two hint levels (or two AI calls)
for one intended request.

AICircuitFailureThreshold/Window/OpenDuration implement the shared
Redis-backed AI circuit breaker (docs/labs.md "Runaway AI retry
storms"): after this many consecutive AI failures within Window, the
breaker opens for OpenDuration and every AI endpoint across every API
replica returns ErrAICircuitOpen instead of calling the provider.

ProvisionTimeoutSeconds must cover docker run + the setup_script's
readiness probe across DockerContainerService.Start's retry loop.
Web-app lab images (lab-python-web, lab-node-web) boot a dev server
via their entrypoint's app-runner before the probe passes — Vite cold
starts alone can take >15s under the 1-CPU/512MB container limits, so
the old 30s budget hard-failed sessions that were about to succeed.
Nested-Docker images additionally need room for startNamed's full
scoped-then-privileged retry on a proxied-socket host: the scoped
attempt runs its entrypoint's own ~70s dockerd-readiness loop to
completion before failing, then the privileged retry needs another
~20-30s to boot dockerd for real — comfortably under this budget with
margin. A real Linux Docker Engine host never hits the retry at all,
so this larger ceiling costs it nothing.

ProvisionReapGraceSeconds is added on top of ProvisionTimeoutSeconds
before lab.expire_sessions reaps a 'provisioning' row — the in-process
goroutine's own context timeout is the normal path (it marks the
session 'failed' itself well before this fires); this is only a
backstop for when that goroutine never got to run at all (e.g. the
backend restarted mid-provision), so it must stay comfortably above
ProvisionTimeoutSeconds to never race the normal path.

ProvisionFailureCircuitBreakerThreshold/Window: if a lab fails to
provision this many times within this window (across all users),
StartSession stops accepting new sessions for it — see
ErrLabProvisioningUnstable. Protects the Docker host from a broken
image/setup_script getting hammered by every student's retry.

IdleTimeoutMinutes is how long a session may go without any activity
(terminal keystroke, verify, file edit, run/submit, ws-token mint —
every one of those bumps last_active_at) before lab.expire_sessions
PAUSES its container. Pausing stops CPU billing without destroying the
student's work; the session is resumed on the next ws-token mint.

IdleReapMinutes is how long a session may stay paused-and-untouched
before it is genuinely closed out and its container destroyed. A paused
container still holds its memory and disk, so it cannot be held forever
— but the student gets a wide window to come back to it, which the old
"kill at 15 minutes" behavior did not give them. expires_at still caps
the whole thing regardless.

FreeTierID is the pricing tier whose running hosted sessions count
against the free-pool cap (LABS_FREE_POOL_MAX_CONCURRENT).

FreePoolRetryAfterSeconds is the Retry-After sent when the free pool is full.

AbuseCPUShare / AbuseStrikeLimit / AbuseIdleMinutes: a container using
at least AbuseCPUShare of its profile's CPU allotment (see
ImageProfile.AbuseCPUPercent) for AbuseStrikeLimit consecutive
one-minute ticks, with no student activity for AbuseIdleMinutes, is
killed as a miner/runaway.

MaxExecOutputBytes caps how much stdout (and, separately, stderr) is
captured from a single sandbox exec. Without a cap, a student can point
any exec-backed endpoint (file read, resources, verify, run) at a
multi-gigabyte file they created in their own container and force the
API process to buffer all of it in memory. Output past the cap is
discarded and the payload is marked truncated.

MaxWriteFileBytes bounds a single lab file write. The workdir is a
3 GB container disk; the API has no business relaying anything close to
that through a JSON request body.

DefaultContainerPidsLimit caps processes per standard lab container
(fork-bomb guard, audit H-12); LABS_PIDS_LIMIT overrides it.
NestedContainerPidsLimit is higher: a nested dockerd plus its own
containers legitimately runs many processes.

ContainerNofileLimit is the soft=hard open-file ulimit per container.

SharedLabNetwork is the legacy shared bridge used when per-session
networks are off. SessionNetworkLabel tags per-session networks so an
operator can prune strays: docker network prune --filter label=...

NestedContainerCPU/NestedContainerMemoryMB size the "nested-docker"
ImageProfile (see profile.go) — a nested dockerd plus a student
`docker build` cannot fit in the default 1 CPU / 512MB; without this
override those sessions OOM silently under any real load even though
they work fine on an otherwise-idle dev machine.

NestedContainerDiskGB bounds the nested dockerd's own storage (image
layers, a student's `docker build` output) on the Kubernetes runtime,
where it's an emptyDir sharing the node's disk — see
KubernetesContainerService.startPod. Unbounded, one nested-docker
session's image pulls/builds could fill the node and evict every other
pod on it, including other students' sessions. The Docker runtime
enforces the same number via --storage-opt (ImageProfile.DiskGB).

NestedLabNetwork isolates nested-Docker (elevated, SYS_ADMIN-holding)
containers onto their own bridge, separate from the shared
"mindforge-labs" network every ordinary (--cap-drop ALL, no added
capabilities) lab container runs on — see docs/labs.md "Nested Docker
labs" for why L2 adjacency to unelevated containers is the risk this
avoids. Must exist (docker-compose.*.yml creates it) and must also be
attached to the labproxy service so the terminal proxy can still reach
these containers' ttyd port. Used as the "nested-docker" ImageProfile's
Network field (see profile.go / main.go's profile catalog).

WarmContainerNamePrefix names pre-provisioned pool sandboxes
("mindforge-warm-{warmID}"), keeping them out of LabCleanupHandler's
"mindforge-lab-" orphan scan — the warm-pool reconciler owns their
lifecycle instead.

ValidationContainerNamePrefix names clean-room grader / build-verify
sandboxes; LabCleanupHandler already sweeps this prefix.

ProbeContainerNamePrefix names the throwaway container the lab agent
creates once at startup to verify --storage-opt support.

SetupScriptTimeoutSeconds bounds a lab's setup_script. It runs at CLAIM
time now (Service.prepareLabEnvironment), so it is on the student's
critical path — a lab whose setup genuinely needs minutes is a lab
authoring problem, not something to widen this for.

DebugIDEContainerCPU/MemoryMB size the "debug-ide" ImageProfile
(docs/debug-labs.md §2: 2 CPU / 2048 MB / 5 GB, not elevated).

DebugIDEContainerDiskGB is the profile's disk allowance, enforced on
Docker via --storage-opt when LABS_STORAGE_QUOTA_ENABLED is on.

DebugGradeTimeoutSeconds bounds one grade.sh invocation
(docs/debug-labs.md §4: symptom/regression/student-test restart the
app, build a fresh grade_<seed> DB, and run the probe/test matrix —
wider than VerifyTask's terminal/guided timeout for exactly that
reason).

DebugGradeCooldownSeconds rate-limits grade.sh invocations per session
(docs/debug-labs.md §4's abuse-defense table: "Spam Check" ->
"Cooldown + existing attempts counter"). Wider than the generic
VerifyRateLimitSeconds because a grade.sh run is far more expensive
(fresh DB + full test/probe matrix vs. one exec).

MaxWriteupReviewsPerSession caps AI-graded written-reflection
submissions (docs/debug-labs.md §6: "≤ 3 per session").

### `const WarmPoolModeAuto, WarmPoolModeFixed, WarmPoolModeOff, ...`

─── Warm pool sizing ────────────────────────────────────────────────────────

The pool is sized per IMAGE from Little's Law — see computeWarmTarget in
warmpool.go for the derivation and for what this replaced.

Warm pool modes (WarmPoolOverride.Mode / lab_warm_pool_decisions.mode).

WarmPoolDefaultMaxSize ceilings any single image's pool when the operator
has set no LABS_WARM_POOL_OVERRIDES size for it. A backstop against a
runaway demand signal, not a tuning knob.

WarmPoolDefaultWarmupSeconds is the assumed warm-start latency for an
image the pool has never successfully started. Deliberately pessimistic:
over-estimating costs one extra idle container, under-estimating hands a
student the cold start the pool exists to prevent. Replaced by the
measured EWMA (lab_image_warmup_stats) after the first sample.

WarmPoolSafetyFactor multiplies the Little's Law target to absorb arrival
burstiness — real lab starts are not Poisson-smooth, a class clicks
together. 2 means "hold twice the average-case need".

WarmPoolMinExpectedArrivals is the floor below which warming is not worth
the RAM: if fewer than this many students are expected to ask for an
image during one of its own warmup windows, the pool holds nothing. This
is what makes a fast image (short W) correctly pool nothing under light
traffic while a slow image at the same traffic still pools — the
distinction the old lab-keyed, W-less formula could not express.

WarmPoolMaxOverrideSize bounds any single LABS_WARM_POOL_OVERRIDES size,
so a mistyped extra zero cannot ask the reconciler to hold 200
containers of one image. The global cap would eventually stop it, but
only after starving every other image's pool first.

WarmupEWMAAlpha weights the newest warm-start measurement in the
per-image moving average. 0.2 tracks a permanent change in start cost
within ~20 samples without letting one slow start move the target.

### `const ScopeModule, ScopeCourse, ScopeStandalone, ...`

─── Enumerations (mirror the DB CHECK constraints) ──────────────────────────

Lab scopes

Lab types

Task graders (mirrors lab_tasks_grader_check / lab_task_version_items_
grader_check — migration 045). 'script' dispatches through the ordinary
verification_script exec path; 'writeup_review' tasks are only ever
completed via POST .../writeup-review, never VerifyTask/SubmitAll. See
backend/internal/labkinds for which lab kinds use which grader.

Debug lab-kind stacks — Go-side convention only (not a DB CHECK; see
migration 045's header comment), mirrored by labkinds.DebugKind.

Debug lab-kind categories — Go-side convention only (open-ended, not a
DB CHECK).

Catalog difficulties (mirrors lab_catalog_meta_difficulty_check — a
closed, platform-wide 4-level rubric shared by courses/paths/labs).

Scenario build statuses (mirrors lab_builds_status_check — generic
build lifecycle, the same for every lab kind).

Workspace layouts

Library visibility (course_modules.lab_id placement eligibility)

Session statuses

### `func isNonTerminalStatus`

isNonTerminalStatus reports whether a session status is still "alive" —
provisioning, running, or paused. Used wherever code must decide if a
session row is still worth acting on (idempotency-key resolution, resume
paths) rather than duplicating the four terminal statuses at each call
site.

### `const EndReasonTimeLimit, EndReasonIdleTimeout, EndReasonProvisionTimeout, ...`

End reasons — mirrors the lab_sessions_end_reason_check CHECK
constraint. time_limit/idle_timeout come from lab.expire_sessions
reaping a running/paused session; provision_timeout is the same job
reaping a session stuck in 'provisioning' past ProvisionReapGraceSeconds;
provision_failed is provisionContainer's own immediate-failure path
(container.Start returned an error before the timeout ever mattered).

EndReasonNoCapacity marks a session whose sandbox could not be scheduled because the cluster
had no free CPU; the student is told to retry (NoCapacityMessage).

NoCapacityMessage is what a student sees when their lab could not be scheduled.

EndReasonResetFailed marks a session terminated because its staged
reset could not bring up a replacement container. The old container is
already gone at that point, so leaving the session "running" would hand
the student a terminal wired to nothing.

EndReasonCPUAbuse marks a session killed by lab.monitor_resources for
sustained unattended high CPU; its status is SessionStatusTerminatedAbuse.

EndReasonUserEnded marks a session the student ended (EndSession), whether
it closed as completed or expired.

Task completion statuses

AI interaction types

Egress rule protocols

Usage event types

Repo-clone statuses (Batch 3 lab-container auto-clone hook — see
Service.runRepoClone). RepoCloneStatusPending exists in migration 023's
check constraint but is unused here: the clone runs synchronously
inside provisionContainer, so a session only ever lands directly on
cloned/failed/skipped.

### `type TaskSnapshot`

─── JSONB payload types ──────────────────────────────────────────────────────

TaskSnapshot is the shape of a single task record stored inside the
lab_task_versions.tasks JSONB array. It freezes the task content at publish
time so future edits to lab_tasks do not alter historical sessions.

VerifyTimeoutSeconds is 0 for the default; see VerifyTimeout.

Grader is GraderScript (default) or GraderWriteupReview — see those
constants' doc comments. Only meaningful for a lab-kind-backed lab
(docs/debug-labs.md); every hand-authored lab type's tasks are always
'script'.

### `type LabOrgConfig`

─── Domain rows ─────────────────────────────────────────────────────────────

DebugUI is org_settings.labs.debug_ui: which workspace composed (debug)
labs render — DebugUIOld (side-panel, the default) or DebugUINew
(mission briefing + Start gate + activity tracking).

### `type LabDefinition`

PreviewPort is the container port where the lab's own application
listens (Django/FastAPI/Vite web labs); 0 = no live preview pane.
Served to the browser through labproxy's /preview/{token}/ proxy.

Language is the authoritative language for a "code" type lab (required
by the DB CHECK constraint whenever lab_type = 'code'; nil for
terminal/guided/playground labs, which have no student code editor).

RunScript is the instructor-authored sample-test command for sandbox
labs, executed in the session container by POST /sessions/:id/run.
nil = no Run button. Never serialized to students (see labStudentResponse
— only a has_run_script boolean crosses the wire).

WorkspaceLayout selects how the student workspace is arranged: "split"
(default, side-by-side task list + terminal/editor) or "console"
(Google Cloud Shell style — full-width checklist with a collapsible
terminal drawer). See migration 033_lab_workspace_layout.sql.

LibraryVisibility gates cross-org placement via "Add from library":
"private" (this org's instructors only, not listed for placement even
within the org — reserved for future use), "org" (default — any
instructor in the owning org may place it), or "platform" (any org may
place it; sessions count against the placing org's caps/usage — see
docs/debug-labs.md Library open question 1). Never affects a session
already running.

BuildID is the lab_builds row this lab's content was published from —
nil for every hand-authored lab (the overwhelming majority today).
Only set for a lab kind's build (see backend/internal/labkinds); when
set, StartSession picks a variant from it and the labkinds registry
(keyed by LabType) drives seeding/grading/session-payload/debrief.

### `type LabTaskVersion`

[]TaskSnapshot

### `type LabSession`

PausedAt is when the current pause began; nil unless Status is
"paused". Resume folds now()-PausedAt into PausedSeconds and clears it.

EndReason distinguishes an automatic reaper termination (see the
EndReasonXxx constants above) from a normal user-driven end/completion,
which leaves this nil. Set only by lab.expire_sessions and
provisionContainer's own immediate-failure path.

ProvisionError holds the underlying failure detail when EndReason is
provision_timeout/provision_failed — nil otherwise.

ModuleID is the course_modules placement that launched this session,
when started from a course (nil for a standalone/library "try"
session). finalizeTaskPass completes THIS module on full completion —
not lab_definitions.module_id — so a lab placed in two courses
completes the right one in each. See migration 044_course_library.sql.

VariantKey is the debug-lab structural variant this session was pinned
to at StartSession (docs/debug-labs.md Part 2 §B6) — nil for every
non-debug lab type. Chosen once, deterministically, from
hash(user_id, lab_id) and never changed for the life of the session, so
retries, hints, and the debrief all stay consistent with each other.

RequiredPassedAt is set once every required task passed under a
CompleteOnFinish kind: the session stays active until Finish/deadline.

MissionStartedAt is when the student pressed Start on the mission
briefing. nil = still on the briefing (the clock has not started). It is
set at creation for every session that never shows a briefing: labs
without a kind and orgs on the old debug UI.

### `type LabCatalogEntry`

─── Pluggable lab kinds (docs/debug-labs.md; backend/internal/labkinds) ────

See labkinds.VariantView for the generic per-variant shape used at
runtime (seeding, grading, session payload, debrief) — labs.Repo loads a
lab_build_variants row directly into that type so labs never needs its own
parallel copy. What's genuinely labs' own is the catalog/library-facing
summary below.

LabCatalogEntry is one row of GET /api/labs/catalog — student-safe fields
plus the caller's best-known status, for any lab that carries a
lab_catalog_meta row (any lab_type/lab_kind, not just debug — see
migration 045's header comment). Never root cause/fix/rubric/bundles.

Status is "not_started" | "in_progress" | "completed" — the caller's
best (most advanced) session status across every attempt at this lab.

BestScore is the caller's highest score over completed attempts; nil when none.

### `type ActiveLabSession`

ActiveLabSession is a lab_sessions row enriched with the lab's title and
type, for showing a "resume or close" surface across page loads and logins
without the client having to hold any in-memory launch state.

### `type LabAnalytics`

map[taskID]float64

### `func (TaskSnapshot) VerifyTimeout`

VerifyTimeout is the exec cap for this task's verification script: the
authored verify_timeout_seconds clamped to MaxVerifyTimeoutSeconds, or
DefaultVerifyTimeoutSeconds when unset.

## piston.go

### `type labPiston`

labPiston is a minimal Piston API client for code-lab task verification.
It submits the combined student code + verification harness as a single file
and treats exit 0 as passed, non-zero as failed.

### `func (labPiston) Execute`

Execute runs the combined student code + verification harness against Piston.
Returns passed=true when Piston exits 0. The file is named by `codefile.Name`
(Main.java or the public class, main.py, ...): unnamed, Piston calls it
file0.code and that name shows up in compiler errors.

## platform_economics_db_test.go

### `func TestPlatformEconomics`

Two overlapping 1h sessions and one later 1h session: peak 2, 3 lab-hours.

Mark the sessions as having taken 10s to start, and queue one learner:
rejected 90s before their (third) session started.

## profile.go

### `type ImageProfile`

ImageProfile describes the container configuration a lab environment image
gets, resolved once per image via ContainerRuntime.Classify against the
operator's LABS_IMAGE_PROFILES mapping (config.LabsImageProfiles). The zero
value is the "standard" profile — every image with no entry in that
mapping resolves to it, preserving the platform default: normal CPU/mem
(ContainerCPU/ContainerMemoryMB), no elevation, no org-allowlist
requirement, pre-warm eligible.

Adding a second real profile (e.g. a future "gpu" type) means adding one
named ImageProfile value to the catalog in main.go and mapping images to
its name via LABS_IMAGE_PROFILES — no new interface method and no new
branch in either runtime file.

Name identifies the profile ("" = standard/zero-value default,
otherwise a name from the in-code catalog built in main.go, e.g.
"nested-docker" or the future "debug-ide"). Purely a label; Elevated gates privilege.

Elevated marks a profile as requiring real container-escape-relevant
privilege (extra Linux capabilities, a Kubernetes RuntimeClass, an
org allowlist gate) — as opposed to a profile that only resizes
CPU/MemoryMB/disk for a bigger-but-still-sandboxed container (e.g.
the future "debug-ide" profile: 2 CPU / 2 GB / 5 GB, no elevation).
Zero value (false) = not elevated, matching the
standard profile.

CPU/MemoryMB size the container/Pod. Empty/zero falls back to
ContainerCPU/ContainerMemoryMB (the standard profile's implicit
values) — a named profile only needs to set these when it wants
something other than the default.

PidsLimit caps processes (docker --pids-limit). Zero falls back to
the runtime-wide limit (DefaultContainerPidsLimit).

Network is the Docker network the container joins. Empty falls back to
the shared "mindforge-labs" network. Ignored by the Kubernetes
runtime, which has no equivalent per-container network selection.

SkipPreWarm, when true, tells the warm-pool planner to never
pre-provision this image unclaimed — e.g. an idle elevated container
is pure risk with no student waiting on it, and a nested dockerd's
30s+ boot means "ready" can't be verified the way it is for an
ordinary image. Zero value (false) = eligible, matching the standard
profile.

RequiresOrgAllowlist, when true, tells Service.StartSession this image
is never a platform default — it requires an explicit entry in the
requesting org's lab_org_config.allowed_images regardless of how that
list is otherwise configured. Zero value (false) = ordinary allowlist
rules apply (empty list = unrestricted).

DiskGB is the writable-layer quota (docker --storage-opt size). Zero
falls back to ContainerDiskGB.

DockerMechanism selects the Docker-specific elevation applied by
DockerContainerService.buildRunArgs. Ignored by the Kubernetes
runtime.
  ""             — normal container: --cap-drop ALL, no-new-privileges
  "sysbox-runc"  — --cap-drop ALL --runtime sysbox-runc, no added caps
  "rootless-dind" — scoped --cap-add grant for rootless dockerd; may
                    retry once with --privileged if the scoped grant
                    fails (see DockerContainerService.startNamed)

K8sRuntimeClass sets Pod.Spec.RuntimeClassName for images using this
profile. Kubernetes has no equivalent of Docker's --cap-add flags, so
any Elevated profile REQUIRES this to be set —
KubernetesContainerService.startPod fails the session loudly rather
than approximate elevated capabilities on a shared node pool with no
RuntimeClass isolation. A non-Elevated named profile (resource-only,
e.g. debug-ide) needs no RuntimeClass.

K8sExtraVolume, when true, mounts an emptyDir at /var/lib/docker —
today's nested-Docker-only requirement (dockerd's own storage), kept
as an independent knob from K8sRuntimeClass since a future elevated
profile might need a RuntimeClass without this particular volume.

K8sExtraVolumeSizeGB caps that emptyDir (and the container's
ephemeral-storage request/limit, so the scheduler accounts for it too)
— see NestedContainerDiskGB. Zero falls back to that constant, same as
CPU/MemoryMB falling back to ContainerCPU/ContainerMemoryMB. Ignored
when K8sExtraVolume is false.

K8sInternetEgress labels the Pod K8sEgressLabel=K8sEgressInternet so
the chart's templates/networkpolicy-labs.yaml grants it TCP 80 and 443 to
public addresses (RFC1918/link-local still blocked). Unset = DNS only. No
catalog profile sets it (docs/labs.md "Egress Control").

### `const ImageProfileNestedDocker`

ImageProfileNestedDocker names the one real non-standard profile that
exists today (Docker-in-Docker nested labs, e.g. mindforge/lab-docker) —
the in-code catalog entry LABS_IMAGE_PROFILES entries resolve against is
built in main.go.

### `const ImageProfileDebugIDE`

ImageProfileDebugIDE names the resource-only (NOT elevated) profile for the
debug lab image (mindforge/lab-debug): 2 CPU / 2048 MB / 5 GB target.

### `func DebugIDEProfile`

DebugIDEProfile is the catalog entry for ImageProfileDebugIDE, shared by the
server and `coursegen blocks verify` so both size and run the image alike.

### `func (ImageProfile) AbuseCPUPercent`

AbuseCPUPercent is the docker-stats CPU reading (100 = one core) at which a
container of this profile counts as pegged: AbuseCPUShare of the cores it is
allotted (CPU, else ContainerCPU), so a 2-core profile is struck at 180, not
at the 90 a 1-core container hits.

### `const ImageProfileCPUBurst`

A resource-only profile: 2 CPUs with the default memory. For images whose start is bound by CPU (servers booting before
the lab opens) on a node without memory for "debug-ide". See docs/labs.md, "Where the start time goes".

## profile_catalog.go

### `func ResolveImageProfiles`

ResolveImageProfiles maps LABS_IMAGE_PROFILES entries (image -> profile name)
to catalog profiles. Shared by the API server and the lab agent so both
size and harden an image identically.

The in-code catalog today holds "nested-docker", "debug-ide" and "cpu-burst" (see
ImageProfileNestedDocker / docs/labs.md "Nested Docker labs"). Adding a
profile means adding one entry here.

## profile_test.go

### `func TestRequiresRuntimeClass`

TestRequiresRuntimeClass covers the split of Elevated from Name
(docs/debug-labs.md Phase 0): a resource-only profile like the future
debug-ide (named, but not elevated) must NOT be forced through
KubernetesContainerService.startPod's RuntimeClass requirement — only
Elevated does that.

## regression_pinned_build_db_test.go

### `func TestSessionBuildID_RepublishDoesNotRepointInFlightSession`

TestSessionBuildID_RepublishDoesNotRepointInFlightSession guards the debug-lab
republish bug: a session pinned to a task version must keep resolving the
build that version was published from, while a session started after the
republish resolves the new build — even though lab_definitions.build_id has
already moved on.

publish mirrors labbuild's publishLab: new build -> new task version
carrying build_id -> lab_definitions points at both.

## regression_policy_ratelimit_test.go

### `func TestCompletionPolicy_DebugFinishOthersRequiredPass`

Debug labs must complete on finish (optional write-up), not on the last
required pass; kind-less labs keep the required-pass policy.

### `func TestWriteDomainError_RateLimitedSetsRetryAfter`

A *RateLimitedError (even wrapped) must map to 429 with a Retry-After header.

## repo.go

### `type Repo`

Repo executes direct pgx/v5 queries against the labs schema.

### `func NewRepo`

NewRepo builds a Repo from the shared connection pool.

### `func (Repo) GetLab`

─── Lab definitions ─────────────────────────────────────────────────────────

GetLab loads a lab definition visible to the given org. Used for direct
by-id access (standalone labs, library preview/try) — IsRequired here is
lab_definitions.is_required, the legacy org-wide default; a lab reached
through a course placement instead gets its per-placement value from
GetLabByModuleID.

### `func (Repo) GetLabForPlacement`

GetLabForPlacement loads a lab definition visible to orgID for placement
purposes: owned by orgID, OR shipped library_visibility='platform' (any
org may place a platform lab — see docs/debug-labs.md Library open
question 1). Used by library.Service for the Attach eligibility check and
the library preview/try endpoints, where the lab being looked at may not
belong to the caller's own org. GetLab (org_id=$2 only) stays as-is for
every path that must stay strictly own-org (instructor lab management,
admin usage reporting).

### `func (Repo) GetLabForPlacementTx`

GetLabForPlacementTx is GetLabForPlacement inside a caller's transaction, so
a lab created or published earlier in that same transaction is visible
(build publish places the lab it just published, atomically).

### `func (Repo) GetLabByModuleID`

GetLabByModuleID returns the published lab linked to a course module
through course_modules.lab_id (never lab_definitions.module_id — see
migration 044_course_library.sql and docs/debug-labs.md L2). Visible when
the module's course belongs to orgID AND the lab itself is either owned by
orgID or shipped library_visibility='platform'. IsRequired is overridden
with the PLACEMENT's course_modules.lab_is_required, not the lab's own
legacy default, so the same lab can be required in one course and optional
in another.

### `func (Repo) WithVersionConfig`

WithVersionConfig returns a copy of lab whose runtime config (image, scripts,
limits, layout) is the one frozen on task version versionID. lab_definitions
holds only the current copy, which a later release overwrites in place, so
every path acting for a session must read its config through here.

### `func (Repo) GetLabForSession`

GetLabForSession loads the session's lab with the runtime config of the task
version the session pinned at start, never the lab's current copy. It reads
through getLabForPlacement (owned by session.OrgID OR library_visibility=
'platform'), the same visibility StartSession used, so a platform lab owned by
another org stays readable for reset, verify, files and sandbox calls on a
session it started (ticket #552). Read-only: authoring and admin paths keep
GetLab (own org only).

### `func (Repo) TaskVersionBelongsToLab`

TaskVersionBelongsToLab reports whether versionID is one of labID's task versions.

### `func (Repo) GetPublishedVersion`

GetPublishedVersion loads the task snapshot rows for a task version,
ordered by position. TaskSnapshot.ID is the lab_task_version_items
surrogate id (not the mutable lab_tasks id) — it's what completions are
keyed against, scoped to this one version.

An empty result is a legitimate, expected snapshot — `playground` labs
are task-free by design (docs/labs.md), and publish cuts them an empty
version. Returning ErrNotFound here previously made every caller that
loads the snapshot fail closed for those labs, which is why a
playground session could never be ended: EndSession 404'd before it
could compute a terminal status, leaving the row 'running' until the
reaper took it. There is no "version missing" case to distinguish —
versionID always arrives via a NOT NULL FK (lab_sessions.task_version_id
or lab_definitions.published_version_id).

### `func (Repo) GetOrgConfig`

─── Org config ──────────────────────────────────────────────────────────────

GetOrgConfig loads org-level lab config from org_settings.labs jsonb.
Missing rows or empty jsonb return platform defaults with nil error.

Skip empty {}

### `type CreateSessionParams`

─── Sessions ────────────────────────────────────────────────────────────────

CreateSessionParams carries the inputs for a new lab session row.

ReleaseID pins the session to the bundle release active at start; nil for legacy courses.

ModuleID is the course_modules placement that launched this session —
nil for a standalone/library "try" start. See LabSession.ModuleID.

VariantKey pins a debug lab's structural variant for the life of the
session (docs/debug-labs.md Part 2 §B6) — nil for every other lab type.

MissionStartedAt is set for sessions that skip the mission briefing
(see LabSession.MissionStartedAt); nil leaves the clock waiting for Start.

### `const sessionColumns`

sessionColumns is the one column list every lab_sessions read selects, in
the order scanSession scans them.

### `func scanSession`

scanSession scans one sessionColumns row.

### `func (Repo) CreateSession`

CreateSession inserts a new lab_sessions row inside the given transaction.
Returns ErrSessionActive when the per-user-per-lab unique index fires.

### `func (Repo) GetSession`

GetSession loads a session, enforcing that it belongs to userID (IDOR guard).

### `func (Repo) GetSessionByID`

GetSessionByID loads a session without an ownership check. For internal use
only (provisioning goroutines, background jobs).

### `func (Repo) ListActiveSessions`

ListActiveSessions returns every non-test session the user currently has in
an active state (provisioning/running/paused), across all labs, joined with
the lab title/type for display. Used to let a user resume or end a lab after
a page refresh or a fresh login, since that state otherwise only lives in
the browser tab that launched it.

### `func (Repo) GetActiveSessionForLab`

GetActiveSessionForLab returns the active (provisioning/running/paused) session
a user has for a specific lab, if one exists.

### `func (Repo) UpdateSessionRunning`

UpdateSessionRunning marks a session as running and records its container coordinates.
Guarded to 'provisioning': if the user ended the session or the provisioning
sweep reaped it while the sandbox was booting, it returns ErrSessionTerminal
and provisionContainer kills the new container instead of reviving the row.

### `const NonTerminalStatusSQL`

NonTerminalStatusSQL is the `status IN (...)` guard every terminal
transition (completed/expired/failed) appends to its UPDATE, so whichever
path ends a session first wins and later paths (user end, verify, expire/idle
jobs, provisioning sweep, provision failure) are no-ops instead of
overwriting status or end_reason. Single-row transitions rely on this
guarded UPDATE; multi-step ones (EndSession, finalizeTaskPass) also take
LockSessionStatus first and re-check. Exported for lab.expire_sessions.

### `func (Repo) LockSessionStatus`

LockSessionStatus takes the session row lock (SELECT ... FOR UPDATE) inside
the caller's tx and returns the current status for the re-check. Lock order
is session row then reads of child rows; finalizeTaskPass and the reset tx
write lab_task_completions before the session, which is safe because
EndSession only reads completions.

### `func (Repo) EndSessionEarly`

EndSessionEarly expires a session the user ended before passing every
required task, writing end_reason 'user_ended' (migration 079).

### `func (Repo) SwapSessionContainer`

SwapSessionContainer records a staged reset's replacement container
coordinates: bumps reset_count, points container_id/container_host at the
new sandbox, and clears any pause state. Guarded to running/paused: a
session that ended while the replacement booted returns ErrSessionTerminal,
the reset tx rolls back and the caller kills the replacement. Runs inside the same
transaction as the completions wipe / score zero, so a reset is atomic:
the student never observes a session pointed at the new container with the
old score, or vice versa.

### `func (Repo) UpdateSessionRepoClone`

UpdateSessionRepoClone records the outcome of the Batch 3 lab-container
auto-clone hook (see Service.runRepoClone) — status is one of
'cloned'/'failed'/'skipped' (migration 023's check constraint also allows
'pending', unused here since the clone runs synchronously inside
provisionContainer before the session is ever reported ready).

### `func (Repo) UpdateSessionStatus`

UpdateSessionStatus sets a non-terminal session to another status
(code labs: provisioning to running). ErrSessionTerminal when the session already ended.

### `func (Repo) PauseSession`

PauseSession flips a running session to paused and records when the pause
began, so ResumeFromPause knows how much idle time to bill into
paused_seconds. Guarded to only fire from 'running' — a session already
paused, or one that raced to a terminal state, must not be touched.

### `func (Repo) ResumeFromPause`

ResumeFromPause flips a paused session back to running, folding the
just-ended pause into the cumulative paused_seconds cost counter. Guarded
to only fire from 'paused' so an already-running session (a benign
double-resume race) is a no-op rather than double-crediting the counter.

### `func (Repo) UpdateSessionCompleted`

UpdateSessionCompleted marks a session as completed inside a transaction,
recording the completion timestamp and end_reason ('' stores NULL: a
verify that completes the lab is a natural finish; EndSession passes
'user_ended'). Guarded by NonTerminalStatusSQL; ErrSessionTerminal when the
session already ended. Score is deliberately NOT written here
— it is already correct in the DB from MarkTaskPassed's atomic
`score = score + $2`, which ran (in this same transaction) just before the
caller decided the session is now complete. Accepting a score parameter
and overwriting it with an in-memory value was the exact bug: the caller's
copy of session.Score is a snapshot from whenever it was first loaded, so
two concurrent verifies completing different tasks would both compute
their own "final" total and the second write would silently erase the
first task's points. Returns the authoritative post-write score so the
caller doesn't need to guess it.

### `func (Repo) CloseSessionAtDeadline`

CloseSessionAtDeadline closes a session whose deadline passed (called by
requireSessionLive's request-time check). A session whose required tasks
already passed (required_passed_at set — completion policy
CompleteOnFinish, awaiting Finish) is closed as 'completed' with the score
it earned; every other session is 'expired'. Guarded to non-terminal
statuses so repeated calls after the deadline are no-ops. Returns the
status the session ended in ("" when it was already terminal).

### `func (Repo) MarkRequiredPassed`

MarkRequiredPassed records, inside tx, that every required task passed
(CompleteOnFinish sessions). Returns true only the first time, so the
caller credits the course module exactly once.

### `func (Repo) SetWriteupReview`

SetWriteupReview persists the latest write-up review result for the debrief.

### `func (Repo) SetStudentDiff`

SetStudentDiff stores the student's diff captured at Finish.

### `func (Repo) GetSessionDebriefExtras`

GetSessionDebriefExtras returns the persisted write-up review (nil when
none) and student diff ("" when none) for a session.

### `func (Repo) UpdateSessionFailed`

UpdateSessionFailed marks a session 'failed' with the reason it ended and,
when known, the underlying error text — persisted so the cause survives
past the ephemeral slog line that first reported it (mirrors
UpdateSessionRepoClone's *string-error shape). Guarded by
NonTerminalStatusSQL so a late provisioning failure never overwrites a
session the user already ended; ErrSessionTerminal in that case.

### `func (Repo) OrgOwnersAndAdmins`

OrgOwnersAndAdmins returns the user IDs of every admin.manage_org holder
in orgID — the recipients for a lab-provisioning-circuit-breaker
notification, the people who can actually act on a broken lab
image/setup_script.

### `func (Repo) CountRecentProvisionFailures`

CountRecentProvisionFailures counts how many sessions for labID have
failed to provision (end_reason IN provision_timeout/provision_failed)
within the given window — the signal behind ErrLabProvisioningUnstable.

### `func (Repo) ResetTaskCompletions`

ResetTaskCompletions deletes all task completion rows for a session within a tx.

### `func (Repo) ZeroSessionScore`

ZeroSessionScore resets score to 0 within a tx (used on lab reset), along
with the state derived from the cleared completions.

### `func (Repo) GetTaskCompletions`

─── Task completions ────────────────────────────────────────────────────────

GetTaskCompletions returns all task completion records for a session, ordered
by task_id.

### `func (Repo) EnsureTaskCompletion`

EnsureTaskCompletion creates a task completion record if one does not exist,
using ON CONFLICT DO NOTHING for idempotency.

### `func (Repo) IncrementTaskAttempts`

IncrementTaskAttempts atomically increments the attempt counter and returns
the new value.

### `func penalizedPoints`

penalizedPoints docks hintPenaltyPct of points per hint used, never below 0.

### `func (Repo) MarkTaskPassed`

MarkTaskPassed sets a task completion to passed inside a transaction. Returns
ErrTaskAlreadyPassed when the row was not in the pending state.
scoreAdded is the points earned after applying the hint penalty.

### `func (Repo) MarkTaskSkipped`

MarkTaskSkipped sets a pending task completion to skipped.

### `func (Repo) IncrementHintsUsed`

IncrementHintsUsed atomically increments hints_used and returns the new value.

### `func (Repo) GetAIInteractionByCacheKey`

GetAIInteractionByCacheKey returns the cached AI interaction for cacheKey,
or (nil, nil) when none exists yet. The "AI called once" rule (docs/labs.md
"AI Integration") is enforced by this lookup plus InsertAIInteraction's
ON CONFLICT DO NOTHING — never by an app-level lock.

### `func (Repo) InsertAIInteraction`

InsertAIInteraction records a generated AI response, keyed by cacheKey.
ON CONFLICT DO NOTHING targets lab_ai_interactions' partial unique index
on cache_key (migration baseline: `... WHERE cache_key IS NOT NULL`) — the
DB-enforced half of "AI called once": if a concurrent request already won
the insert for this exact (session, task, level), this one is silently
dropped and the caller re-reads the winning row via
GetAIInteractionByCacheKey, never generating (or storing) a second
response for the same cache key.

### `type rowQuerier`

rowQuerier is satisfied by both *pgxpool.Pool and pgx.Tx, so
CountPassedNonOptionalTasks can run either as a standalone read (EndSession)
or against an in-flight transaction (finalizeTaskPass's completion check,
which must see that same transaction's just-written MarkTaskPassed row —
querying via the pool instead would hit a different connection and see
pre-commit, stale state).

### `func (Repo) CountPassedNonOptionalTasks`

CountPassedNonOptionalTasks counts how many of the given task IDs have a
passed completion record for the session, via q (either r.pool for a
standalone read or an open tx to see uncommitted writes in the same
transaction).

### `type VariantRecord`

─── Lab-kind builds (docs/debug-labs.md; backend/internal/labkinds) ─────────

VariantRecord is one lab_build_variants row as stored: bundle KEYS + sha256
(never the bytes — bundles live in the private object store), plus the
generic student-safe/kind fields. Service.loadVariant downloads and
sha256-verifies the bundles into a labkinds.VariantView.

### `func (Repo) ListVariantKeys`

ListVariantKeys returns every variant_key of buildID in a stable order, so
the hash(user_id, lab_id) % N pick in StartSession is deterministic.

### `func (Repo) GetVariantRecord`

GetVariantRecord loads one lab_build_variants row (without bundle bytes).

### `func (Repo) TaskVersionBuildID`

TaskVersionBuildID returns the lab_builds row a task version was published
from (nil for every hand-authored lab's versions).

### `func (Repo) UpdateSessionVariantKey`

UpdateSessionVariantKey pins a session's variant inside the StartSession tx.

### `func (Repo) ListCatalog`

ListCatalog returns published, org-visible labs carrying lab_catalog_meta
matching the optional filters (any lab_type; kind filters lab_type), with
the caller's best session status per lab (completed > in_progress >
not_started).

### `func (Repo) CountWriteupReviews`

CountWriteupReviews counts a session's writeup_review AI interactions.

### `func (Repo) GetModuleCourseID`

GetModuleCourseID returns the course a course_modules placement belongs to
— used to complete a library-placed lab against the placing course.

### `func (Repo) CanAccessLab`

CanAccessLab reports whether userID may read or start lab. Labs reached
through a course placement (moduleID set) or scoped to a course/module
follow the course rule used by courses.GetModuleContent: the caller must be
enrolled, the placement must be a free preview, or the caller must hold
courses.edit (authors QA the labs they place). A standalone lab with no
module is never open to everyone: it needs an author permission, enrollment
in a course that places it, a subscribed path that lists it, or a project
assignment that uses it — the catalog is not a way in.

### `func (Repo) canAccessStandaloneLab`

canAccessStandaloneLab is CanAccessLab's rule for a lab opened without a
module: lab authors, or a learner reaching it through an enrolled course
placement, a subscribed path item, or a project assignment team.

### `func (Repo) PlacementModuleID`

PlacementModuleID returns the first course module (section then module order)
that places labID, or "" when the lab is not placed in any module.

## repo_access_db_test.go

### `func TestCanAccessLab_RequiresEnrollmentForCourseLabs`

TestCanAccessLab_RequiresEnrollmentForCourseLabs guards the audit finding
that lab read/start ignored enrollment for course-placed labs.

A lab opened without a module is not open to everyone either.

Course-scoped lab requires enrollment too.

Enrollment in the course placing the lab also opens it without a module.

## repo_mission.go

### `func (Repo) StartMission`

StartMission starts the mission clock: the session keeps its original time
budget (expires_at - started_at) but counts it from now. A no-op when the
mission already started or the session is not running.

### `func (Repo) InsertActivity`

InsertActivity stores a validated batch, dropping whatever would push the
session past ActivityMaxPerSession.

### `func (Repo) ActivitySummary`

ActivitySummary aggregates a session's recorded events.

### `func (Repo) SetDebugUI`

SetDebugUI merges debug_ui into org_settings.labs, leaving the namespace's
other keys (concurrency, durations, allowed images) untouched.

## repo_module_lab_id_db_test.go

### `func seedLabFixture`

seedLabFixture inserts the minimum org/user/course/section/module rows a
DB-backed labs test needs, plus one published lab linked through
course_modules.lab_id (migration 044_course_library.sql) — the resolution
path GetLabByModuleID now uses instead of lab_definitions.module_id.

lab_definitions first (module_id NULL — the legacy column, unused on
this resolution path) since course_modules.lab_id's FK is DEFERRABLE
INITIALLY DEFERRED specifically so either insert order works; here we
have the lab row ready before the module needs to reference it.

### `func TestGetLabByModuleID_ResolvesThroughLabID`

TestGetLabByModuleID_ResolvesThroughLabID is the regression check for the
fork bug (docs/debug-labs.md L0): resolution must go through
course_modules.lab_id, not lab_definitions.module_id (which this fixture
deliberately leaves NULL), and must return the PLACEMENT's
lab_is_required, not the lab's own legacy default.

### `func TestGetLabByModuleID_CrossOrgRejected`

TestGetLabByModuleID_CrossOrgRejected confirms a module in one org never
resolves a lab through a course belonging to another org, even if the
caller somehow guesses a real module id.

## repo_usage.go

### `func (Repo) RecordSessionContainerUsage`

─── Usage metering (writer) ─────────────────────────────────────────────────

lab_usage_events existed in the schema with no writer and no reader before
this file — every cost/reporting feature docs/labs.md describes for it was
schema-only. RecordSessionContainerUsage / RecordSessionContainerUsageBatch
are the writer: called once per session, at the moment it closes out
(EndSession, finalizeTaskPass's completion path, and every reaper closure
in jobs/handlers/labs.go). The partial UNIQUE index from migration 011
(session_id WHERE event_type='container_seconds') makes the write safe to
call more than once for the same session — the reaper in particular
retries on failure, and a retried batch must not double-bill an org.

The billed quantity is elapsed wall-clock time minus paused_seconds: a
paused container holds no CPU (see docs/labs.md paused_seconds comment),
so counting paused time as container_seconds would overcharge for exactly
the optimization idle-pause exists to provide.

RecordSessionContainerUsage inserts one container_seconds usage event for
sessionID, if the session actually had a container and no event has been
recorded for it yet. Safe to call on a session with no container (code
labs) or one that already has a recorded event — both are no-ops.

The same statement also accrues the session's seconds onto the owning
user's usage_counters lab_hours row for the current month — the pre-flight
half of the individual-plan lab_hours quota lives in
Service.StartSession (entitlements.Service.MonthlySecondsUsed), this is
the accrual half (docs/entitlements.md §6's "flush periodically, not on
every tick"). Keyed by user_id regardless of whether the session belongs
to an individual or a real org account: org accounts have no lab_hours
plan_limits row (see migration 019), so nothing ever reads these rows for
them — same "extra data nothing reads yet" as any per-user usage table,
not something that needs its own conditional here. The second insert is
a no-op (0 rows) exactly when the first one was, via the usage_row CTE
joining back to it — a retried call cannot double-accrue.

### `func (Repo) RecordSessionContainerUsageBatch`

RecordSessionContainerUsageBatch is RecordSessionContainerUsage for many
sessions in one round trip — used by the reaper, which closes out up to
100 sessions per tick and would otherwise need a query per row. The extra
agg CTE (vs. the single-session version above) collapses multiple
sessions belonging to the same user into one usage_counters row before the
final INSERT — Postgres rejects an INSERT ... ON CONFLICT DO UPDATE that
would touch the same conflict target twice in one statement, which two
sessions for the same user closing in the same batch would otherwise do.

### `type OrgLabUsage`

─── Usage reporting (reader) ────────────────────────────────────────────────

Three rollups over the same lab_usage_events + lab_sessions data, one per
grain an org admin actually asks "who/what is burning compute" about:
the whole org, per course, per student. All three are windowed and scoped
to a single org_id — there is no cross-org variant, matching every other
admin-facing lab query in this package.

OrgLabUsage is the org-wide rollup: total container time, total sessions,
and a breakdown by lab so a spike is traceable to a specific lab/image.

### `type LabUsageRow`

LabUsageRow is one lab's contribution to an org-wide usage window.

### `func (Repo) GetOrgLabUsage`

GetOrgLabUsage summarizes container_seconds usage for orgID within the
trailing window, both as a total and broken out per lab.

### `type CourseLabUsageRow`

CourseLabUsageRow is one course's contribution to an org-wide usage
window. Standalone/course-less labs (module_id NULL or course_id NULL)
are excluded — there is no course to attribute them to.

### `func (Repo) GetCourseLabUsage`

GetCourseLabUsage breaks down container_seconds usage by course for orgID
within the trailing window.

### `type StudentLabUsageRow`

StudentLabUsageRow is one student's contribution to an org-wide usage
window.

### `func (Repo) GetStudentLabUsage`

GetStudentLabUsage breaks down container_seconds usage by student for
orgID within the trailing window, highest usage first — the shape an admin
wants for spotting a single account burning disproportionate compute.

### `func (Repo) RecordValidationUsage`

RecordValidationUsage meters clean-room grading time (validation_seconds)
against the org, keyed to the session that triggered it (sessionID "" =
build verification, which has no session: stored as NULL).

## repo_warm.go

### `type ClaimedWarmContainer`

─── Warm container pool ─────────────────────────────────────────────────────

Storage layer for the demand-driven warm pool. Three tables:
  lab_warm_containers     — one row per pre-warmed sandbox (warming/ready/claimed)
  lab_warm_pool_decisions — audit log: every scaling decision + the exact
                            signal snapshot it was computed from
  lab_image_warmup_stats  — measured warm-start latency per image (EWMA)

Everything here is keyed by IMAGE, never by lab. A warm sandbox pre-pays its
image's boot cost and nothing else; the lab-specific work (starter files,
setup_script) is applied at claim time by Service.prepareLabEnvironment, so
any ready container of the right image serves any lab that uses it. See
migration 013_warm_pool_by_image.sql for what this replaced and why.

The planner (warmpool.go) is the only writer of decisions and stats;
StartSession's fast path (service.go provisionContainer) is the only claimer.

ClaimedWarmContainer is the result of atomically claiming one ready warm
sandbox for a session.

### `func (Repo) ClaimWarmContainer`

ClaimWarmContainer atomically claims the oldest ready warm container for the
given image and binds it to sessionID. FOR UPDATE SKIP LOCKED makes
concurrent claims across API replicas race-free: each caller either gets its
own row or (nil, nil) when the pool is empty.

Image is the whole key. A container is never reserved for one lab, so a
student opening any of the fourteen labs that share mindforge/lab-k8s can
claim any warm k8s sandbox — the reason a single pool now covers what used
to need fourteen.

### `func (Repo) DeleteWarmContainer`

DeleteWarmContainer removes a warm-pool row, e.g. after its container was
found dead at claim time. The container itself is the caller's problem.

### `func (Repo) InsertWarmContainer`

InsertWarmContainer creates a 'warming' row and returns its id — the id
doubles as the container name suffix ("mindforge-warm-<id>") so the cleanup
job can map orphaned containers back to rows.

### `func (Repo) MarkWarmContainerReady`

MarkWarmContainerReady records a successfully provisioned sandbox's
coordinates and flips the row to 'ready', making it claimable.

### `type WarmPoolImage`

WarmPoolImage is one pool-eligible sandbox image with its current occupancy
and measured warm-start latency. LabCount is how many published labs use it
— never an input to sizing (demand is measured from sessions, not catalog
size), only context for the admin view.

### `const warmPoolImagesQuery`

warmPoolImagesQuery is the platform-wide image listing behind ListWarmPoolImages.

Note what is NOT here versus the per-lab predecessor: no published_version_id
correlation on the occupancy counts. A warm container no longer pins a task
version, so republishing a lab cannot strand its pool — that entire class of
churn disappeared with the key change.

### `func (Repo) ListWarmPoolImages`

ListWarmPoolImages returns every pool-eligible image across ALL orgs — the
planner's view, since warm containers are shared infrastructure the
reconciler sizes platform-wide. NOT org-scoped: reachable over HTTP only
through the platform-staff-guarded warm-pools route.

### `func (Repo) CountPlatformActiveUsers`

─── Demand signals ──────────────────────────────────────────────────────────

Every signal is aggregated per IMAGE (lab_sessions joined to
lab_definitions.environment). Aggregating at the image level is not just a
key change — it makes the signals statistically usable. Per lab, a typical
lab saw 0-2 starts an hour, so the sizing formula was reading noise; summed
across the fourteen labs sharing an image it reads actual arrival rate.

CountPlatformActiveUsers approximates "users with the app open right now":
distinct users with lab activity or an access-token refresh inside the
window. Refresh tokens rotate periodically while a client is open, so this
catches users browsing courses who haven't touched a lab yet — the exact
population that might start one.

### `func (Repo) CountRecentStartsByImage`

CountRecentStartsByImage returns real (non-test) session starts per image in
the trailing window — the strongest "demand is happening now" signal, and the
arrival rate the Little's Law target is computed from.

### `func (Repo) CountEnrolledActiveByImage`

CountEnrolledActiveByImage returns, per image, how many currently-active
users are enrolled (uncompleted) in a course containing a lab that uses it —
the population that could plausibly open one of those labs next.

### `func (Repo) HistExpectedStartsByImage`

HistExpectedStartsByImage estimates starts in the upcoming hour from the same
hour-of-week over the trailing 4 weeks (average per week). Windows that
straddle midnight under-count slightly — acceptable for a conservative
planner that treats history as a secondary signal.

### `func (Repo) CountScheduledStartsByImage`

CountScheduledStartsByImage returns, per image, how many students are on a
schedule that opens a lab using that image within the next hour: group
assignments whose group starts_at falls in the window, plus module-level unlock
times (course_modules.starts_at) counted against uncompleted enrollments.

This is the one signal that must not be averaged away — a group of 40
students starting at 09:00 is a known, dated spike, and it is exactly what a
demand-driven pool exists to absorb.

### `func (Repo) RecordWarmupSample`

─── Measured warm-start latency ─────────────────────────────────────────────

RecordWarmupSample folds one observed warm-start duration into the image's
exponentially weighted moving average. Called after every successful warm
start, so the planner sizes from what the fleet actually does rather than a
hardcoded guess — an image that gets slower (a heavier base, a busier host)
grows its pool on its own, and a fast image stops holding containers it never
needed.

EWMA rather than a plain average so a permanent change in warm-start cost is
tracked within a few dozen samples instead of being drowned by months of
history; alpha is WarmupEWMAAlpha.

### `type StaleWarmContainer`

─── Pool lifecycle (reconciler) ─────────────────────────────────────────────

StaleWarmContainer is a pool row that no longer serves any purpose.

true when the reconciler owns removing the container

### `func (Repo) ListStaleWarmContainers`

ListStaleWarmContainers finds rows to retire:
  - ready/warming rows whose image is no longer used by ANY published,
    container-backed lab (kill container + delete row)
  - claimed rows whose session ended (delete row only — the session
    lifecycle owns that container)
  - warming rows stuck longer than stuckAfter (delete row; the orphan
    cleanup job removes any half-started container by name)

### `func (Repo) ListExcessReadyWarmContainers`

ListExcessReadyWarmContainers returns up to limit of the OLDEST ready
containers for an image — scale-down candidates. Pool members are fungible
(same image, no lab binding), so "oldest first" is only a recycling
preference, never a correctness requirement. The caller computes limit as
Ready-target; a non-positive limit returns no rows. Selection here is NOT the
removal itself — see DeleteReadyWarmContainer, which re-checks status='ready'
atomically at delete time so a container a student claims between this SELECT
and that DELETE is never destroyed out from under their session.

### `func (Repo) DeleteReadyWarmContainer`

DeleteReadyWarmContainer atomically deletes a warm-pool row ONLY if it is
still 'ready' — the scale-down counterpart to ClaimWarmContainer's
FOR UPDATE SKIP LOCKED claim. Without this atomicity, a container listed
by ListExcessReadyWarmContainers could be claimed by a student's
StartSession in the window between that SELECT and this DELETE, and the
reconciler would then kill a container a live session now depends on.
deleted=false means exactly that race happened: the row is already gone
(or already claimed) and the caller must NOT call runtime.Kill on the
container it looked up before this call.

### `func (Repo) WarmContainerExists`

WarmContainerExists reports whether a pool row with this id exists — used
by the orphan cleanup job to decide if a "mindforge-warm-<id>" container is
still owned by the pool.

### `type WarmPoolDecision`

─── Decision audit log ──────────────────────────────────────────────────────

WarmPoolDecision is one scaling decision: what was decided (target), what
it replaced (previous_target), when (decided_at), and based on which exact
inputs (raw JSON signal snapshot) and reasoning (human-readable).

### `func (Repo) InsertWarmPoolDecision`

InsertWarmPoolDecision appends one decision to the audit log.

### `func (Repo) LatestWarmPoolDecisions`

LatestWarmPoolDecisions returns the most recent decision per image.

### `func (Repo) PruneWarmPoolDecisions`

PruneWarmPoolDecisions drops audit rows older than the retention window so
the log stays bounded (one row per image per change + heartbeats).

## routes.go

### `func New`

New wires the full labs dependency graph and returns the HTTP handler.
coursesSvc completes the course module wrapping a lab once its session
finishes. container is the lab sandbox runtime (Docker or Kubernetes) —
selected once by the caller (internal/api/router.go) based on
config.LabsRuntime, so both the HTTP handler and the reaper job handlers
(internal/jobs/handlers/labs.go) share one runtime instance. repoPreparer
is the Batch 3 lab-container auto-clone hook's optional dependency — pass
nil when GitLab isn't configured (see RepoPreparer's own doc comment in
service.go); internal/api/router.go passes gitlabRouter.Service() here.
notifSvc backs notifyRepeatedProvisionFailures (see service.go).
entitlementsSvc backs the individual-tier lab quota checks (see
NewService's doc comment). aiProvider backs RequestHint (see service.go);
the same "AI called once" cache/circuit-breaker rules as every other AI
feature apply — see docs/labs.md "AI Integration".
bundleStore is the private, never-public object store lab-kind workspace/
grader bundles live in (storage.PrivateStore) — nil is valid (a deploy
with no MinIO configured simply can't run lab-kind sessions; every other
lab type is unaffected).

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts all student-facing lab endpoints onto the given router.
The caller is responsible for applying RequireAuth and RequireCSRF middleware
before this; session ownership (IDOR) is enforced inside each handler.
Starting a session spends sandbox compute, so it is gated on practice.use,
or courses.edit so course authors (tenant_admin holds no learner codes) can
QA the labs they place in courses; the catalog is author-only.

Pluggable lab kinds (backend/internal/labkinds): generic across kinds.
The catalog is the authors' browse-all view; learners reach labs only
through a course, path or assignment (see Repo.CanAccessLab).

Mission mode (orgs on org_settings.labs.debug_ui = "new"): start gate + activity.

Sandbox workspace: port discovery + HackerEarth-style Run/Submit.

### `const permManageOrg`

permManageOrg is the org-administration permission code gating the admin APIs.

### `func (Handler) RegisterAdminRoutes`

RegisterAdminRoutes mounts the /admin/labs/warm-pools and /admin/labs/usage
APIs. Gated on admin.manage_org, the same permission that already governs
org-wide operational settings — compute-usage reporting and warm-pool
observability are org-scoped operational reads, not a distinct permission
domain.

Warm-pool observability is platform-wide infrastructure (one pool shared by
every tenant), so it is platform-staff only; usage and settings stay org-scoped.

Warm-pool sizing has no write endpoint: the pool is keyed by image and shared
across every tenant, so a per-org write would let one org's admin resize
infrastructure the others depend on. Sizing is automatic, with
LABS_WARM_POOL_OVERRIDES as the operator-level escape hatch — see
HandleListWarmPools.

## run.go

### `const snippetRateLimitSeconds, DefaultSnippetDailyLimit, snippetQuotaWindow, ...`

─── Standalone snippet execution (in-lesson code runner) ────────────────────

Lesson code blocks are illustrative, not graded: there is no lab session,
no verification harness, no attempts tracking and no scoring. The endpoint
just pipes the snippet through Piston and returns raw stdout/stderr plus
the exit status, gated by auth and a per-user rate limit.

snippetRateLimitSeconds is the per-user cooldown between snippet runs.

DefaultSnippetDailyLimit is the per-user daily snippet-run quota when
LABS_SNIPPET_DAILY_LIMIT is unset.

snippetQuotaWindow is the rolling window the daily quota is counted over.

maxSnippetCodeBytes bounds the request body — lesson snippets are small.

### `type SnippetResult`

SnippetResult is the response body for POST /api/labs/run.

### `func (Service) RunSnippet`

RunSnippet executes a standalone code snippet through Piston without a lab
session. language must already be validated against the Piston allow-list
(see HandleRunSnippet) so arbitrary interpreter names never reach the
executor.

Per-user rate limit — snippet runs share one cooldown regardless of
which lesson they come from. Fail open on Redis errors (same policy
as VerifyTask).

Daily quota (sliding 24h, Redis-backed via the shared limiter). One
limit for every plan: entitlements has no per-plan quota hook to reuse.

### `func (Handler) HandleRunSnippet`

HandleRunSnippet executes a standalone lesson code snippet through Piston.
No lab session is required — authentication plus a per-user rate limit
only. The language is validated against the fixed Piston allow-list here,
before it ever reaches the executor.

	POST /api/labs/run

## runtime.go

### `type ContainerInfo`

ContainerInfo describes one live lab sandbox for orphan-scan purposes —
returned by List so the cleanup job can reconcile against lab_sessions
without needing runtime-specific knowledge (container IDs vs Pod names).

StartedAt is when the sandbox's container started running; zero when
the runtime does not report it or the sandbox is not running yet. Age
checks of live work use it so time spent Pending/pulling does not count.

### `type ContainerRuntime`

ContainerRuntime provisions and controls lab sandboxes. DockerContainerService
(container.go) implements it via the Docker CLI for VPS/Compose deploys;
KubernetesContainerService (runtime_kubernetes.go) implements it via the
Kubernetes API for cluster deploys. Selected once at startup based on
config.LabsRuntime — see internal/api/router.go.

Start provisions a new sandbox for the given session. It returns as soon
as the sandbox exists — it does NOT wait for the image's background
services to come up and does NOT run any lab setup. Callers pair it with
WaitContainerReady (the image's own readiness contract) and then
Service.prepareLabEnvironment (the lab's starter files + setup_script),
which is exactly what makes a warm sandbox interchangeable between every
lab sharing its image. containerHost is "<host>:7681", dialed directly by
labproxy for the in-browser terminal.

StartWarm provisions a pool sandbox that is not yet bound to any
session — identical to Start except it is named after the
lab_warm_containers row ("mindforge-warm-<warmID>") so the cleanup job
can reconcile warm sandboxes against the pool table instead of
lab_sessions. When a session later claims it, the container keeps its
warm name; the session row carries the coordinates.

StartValidation provisions a short-lived sandbox named
ValidationContainerNamePrefix+id ("mindforge-validate-<id>") — the
clean-room grader and build/verify jobs. Named so LabCleanupHandler's
existing mindforge-validate- sweep reaps it if its owner dies. Same
hardening/profile as Start; callers Kill it when done.

Kill force-removes a sandbox by ID.

Exec runs a script inside the sandbox as its default non-root user.
exitCode is 0 on success; a process exit error yields the real exit
code without propagating an error value. Implementations MUST bound
captured output at MaxExecOutputBytes per stream — the script is
effectively student-controlled (it can cat any file in their own
container), so unbounded capture is an API-process OOM waiting to
happen.

ExecStdin is Exec with a byte stream piped to the script's stdin —
used by WriteFile to deliver file content without ever embedding it in
the command string. Two problems that come from embedding student
content directly in a shell command (the pre-fix WriteFile heredoc)
don't exist here even in principle: there is no delimiter or quoting
scheme for arbitrary bytes to break out of, and there is no host
execve() argument-length ceiling to hit (Linux caps a single argv
string at MAX_ARG_STRLEN, ~128KB — comfortably smaller than a single
source file) since stdin is a stream, not part of argv.

ExecCapture runs script as the sandbox's non-root user and returns up
to maxBytes of stdout (stderr stays at MaxExecOutputBytes). Used to
pull a bundle/tar out of a sandbox (workspace copy for clean-room
grading, build rendering), where MaxExecOutputBytes is far too small.
Trusted-only: never reachable from a student-supplied script — callers
pass fixed scripts they authored. No per-call timeout param; the
caller's ctx bounds it.

ExecSetup runs a lab's setup_script, the one exec that carries an
instructor-authored script. Kept as its own method rather than a bool on
Exec so "which call sites run setup" stays answerable by grep: exactly
one caller, Service.prepareLabEnvironment.

Both runtimes run it as the image's default user (Docker: no --user
override; Kubernetes cannot override the Pod user at all). Lab images
are built so setup does not require root (world-writable workdir,
traversable home); see lab-images/*/entrypoint.sh.

IsRunning reports whether the sandbox is currently up.

Pause suspends a sandbox's process tree without destroying it, so an
idle session stops burning CPU while keeping the student's work intact
(lab.expire_sessions pauses at IdleTimeoutMinutes). Kubernetes has no
Pod-level pause primitive, so its implementation reports
ErrPauseUnsupported and the reaper leaves the session running until the
harder IdleReapMinutes / expires_at deadlines close it out.

Unpause resumes a paused sandbox — the counterpart to Pause, called
from Service.ensureContainerResumed before any exec or terminal
attach. A no-op on runtimes that never pause.

CPUPercent returns the sandbox's current CPU use on the docker-stats
scale (100 = one full core). Runtimes with no such counter report
ErrStatsUnsupported; lab.monitor_resources skips them.

List returns every live sandbox whose name starts with namePrefix (e.g.
"mindforge-lab-" or "mindforge-validate-") — used by LabCleanupHandler
to find and remove sandboxes with no corresponding active session row.

Classify resolves image to its ImageProfile via this runtime's
operator-configured mapping (config.LabsImageProfiles) — the ONLY
thing that decides elevated container config, never the image
string's own content or any instructor-authored field. An image with
no mapping resolves to the zero-value ImageProfile (standard: default
CPU/mem, no elevation, no org-allowlist requirement, pre-warm
eligible). Service.StartSession uses ImageProfile.RequiresOrgAllowlist
to also require the image be in the requesting org's lab_org_config.
allowed_images before a session for it is allowed to start, and the
warm-pool planner uses ImageProfile.SkipPreWarm to decide whether to
ever pre-provision one unclaimed.

### `type IsolatedStarter`

IsolatedStarter is implemented by runtimes that can start a validation
sandbox with no network at all. Offline content verification requires it and
refuses to run on a runtime without it (fail closed, never "network on").

### `type QuotaReporter`

QuotaReporter is implemented by runtimes that know whether per-container disk
quotas are enforced. Untrusted (tenant) content is verified only where they are.

### `const ReadinessProbePath, ReadinessProbeTimeoutSeconds, ReadinessPollInterval`

─── Image readiness contract ────────────────────────────────────────────────

A sandbox is "ready" when the background services its image starts (lab-k8s:
etcd + kube-apiserver + kube-controller-manager + kube-scheduler + kwok;
lab-docker: rootless dockerd) are actually serving. That is knowledge the
IMAGE owns, so the image ships the check as an executable at
ReadinessProbePath and the platform just polls it. Two things follow:

  - Warm containers can be pooled per image. "Ready" no longer means "some
    lab's setup_script happened to pass", it means "this image's services
    are up" — the same statement for every lab that shares the image.
  - Lab authors stop hand-writing readiness loops in setup_script. The
    previous design had every k8s lab open with `kubectl cluster-info ||
    exit 1` and every Docker lab with a 70-iteration `docker info` poll,
    re-deriving one image-level fact in 20 places, and container.go
    compensated by blindly retrying setup_script 10 times because it could
    not tell "not ready yet" from "genuinely broken".

An image with no probe (lab-node-web, lab-python-web — nothing to wait for
beyond the shell) is ready the moment it starts, which is what the
`[ -x ... ] || exit 0` prefix encodes.

ReadinessProbePath is where a lab image places its own readiness check.
Must exit 0 when the sandbox is serving, non-zero while it is still
coming up. Absent or non-executable = ready immediately.

ReadinessProbeTimeoutSeconds bounds a single probe invocation, so a
wedged probe costs one interval instead of the whole budget.

ReadinessPollInterval is the gap between probe attempts.

### `const readinessProbeScript`

readinessProbeScript runs the image's probe, treating "no probe shipped" as
ready. Kept as one string constant so both runtimes issue byte-identical
checks — a readiness definition that drifted between Docker and Kubernetes
would make pool behaviour depend on the deploy target.

### `func ProbeContainerReady`

ProbeContainerReady runs the image's readiness check exactly once. Used on
its own when claiming a warm sandbox: that container already passed the probe
when the planner published it, so this is a liveness re-check, and a single
failed probe means "this one is spoiled, cold-start instead" rather than
"wait longer" — blocking there would hand the student the very delay the pool
was holding the container to avoid.

### `func WaitContainerReady`

WaitContainerReady blocks until the sandbox's image reports ready, ctx
expires, or the sandbox dies. Returns the time waited, which the warm-pool
planner feeds into its measured per-image warmup average (Little's Law
sizing needs a real number, not a guess).

A dead container short-circuits: without that check a sandbox whose
entrypoint exited (lab-k8s's `exit 1` when kube-apiserver never came up)
would be polled uselessly until the caller's whole provisioning budget
drained, turning a 5-second failure into a 3-minute one.

## runtime_kubernetes.go

### `const podPollInterval`

podPollInterval bounds how often Start polls for a lab Pod to reach Running
with an assigned IP. The overall wait is bounded by the caller's ctx
(labs.ProvisionTimeoutSeconds).

### `const sessionPodDeadline`, `warmPodDeadline` (pod activeDeadlineSeconds)

A backstop so a lab pod cannot outlive its session if LabExpireHandler and
LabCleanupHandler never run (backend outage, bug). Kubernetes counts
activeDeadlineSeconds from the pod's status.startTime (image pull and init
included), lets it be lowered but never raised on a live pod, and on expiry
marks the pod Failed with reason DeadlineExceeded without deleting it. So the
value is set once at create from the hard maximum a session can ever reach:

- session pods: 2 x MaxSessionDurationCap (240 min, clamped in StartSession
  and enforced by the content lint) because StartMission can re-base
  expires_at to now + full duration just before the original deadline, plus
  30 min grace = 8h30m. Pause does not move expires_at, and a reset starts a
  fresh pod whose clock starts later, so neither raises the bound.
- warm pods: warmReadyMaxAge (6h) + the session value, because a warm pod
  becomes a session pod at claim. ClaimWarmContainer only claims rows younger
  than warmReadyMaxAge and retireStale kills older ready ones, so a claimed
  pod always has at least the full session value left.
- validation pods: none; LabCleanupHandler already caps them at 15 min.

The backstop only fires after expires_at has passed, so when the backend
recovers hardExpireOverdue closes the session with EndReasonTimeLimit as
usual: Snapshot fails fast on the dead pod (best effort), and Kill deletes the
Failed pod (NotFound is ignored), removing the leftover object.

### `var apiRetryBackoff`

apiRetryBackoff rides out a Kubernetes API server that is briefly saturated (a deploy or image build
on the same node): about 1s, 2s, 4s between four attempts, well inside the provisioning timeout.

### `func isTransientAPIError`

isTransientAPIError reports errors worth retrying: the API server timed out, was overloaded or
unreachable. Anything the server answered deliberately (NotFound, AlreadyExists, Forbidden, Invalid)
is not transient.

### `type KubernetesContainerService`

KubernetesContainerService implements ContainerRuntime by running each lab
sandbox as its own Pod in a dedicated namespace, via the in-cluster
Kubernetes API. See DockerContainerService (container.go) for the
VPS/Compose equivalent.

Kubernetes Pod exec has no equivalent of `docker exec --user root`: exec
always runs as the container's own configured user (whatever the image's
Dockerfile USER sets), never an override. So under this runtime, a lab's
setup_script runs as the image's default user, not root. lab-images/lab-k8s
already self-provisions everything internally as labuser at container boot
and is unaffected; any future lab image whose setup_script assumes root
needs that logic moved into the image's own entrypoint instead.

profiles mirrors DockerContainerService's field (see container.go) —
the Kubernetes runtime's equivalent operator-configured image ->
ImageProfile mapping. Unlike Docker there is no --cap-add escape
hatch here: startPod requires ImageProfile.K8sRuntimeClass to be set
for any profile with a non-empty Name, and fails the session rather
than approximate elevated capabilities on a shared node pool with no
RuntimeClass isolation.

registry is config.LabsImageRegistry — see its doc comment. Empty
means Pod specs use the bare image name unchanged.

validationRequests sizes validation/clean-room Pods' requests against
their limits (LABS_VALIDATION_*_REQUEST_PCT).

sessionRequests sizes student session and warm Pods' requests; the zero value
means FullRequests (see sessionReq).

sessionUnschedulableGrace is unschedulableGrace for student session Pods (0 = wait for ctx).

unschedulableGrace is how long a VALIDATION Pod may sit
PodScheduled=False/Unschedulable before StartValidation gives up with
ErrUnschedulable (config.LabsPodUnschedulableGrace). Student session and
warm Pods keep waiting for their caller's ctx: a cluster autoscaler may
legitimately need minutes to add a node for them.

### `type RequestPct`

RequestPct is a Pod's resource requests as a percentage of its limits.
{100, 100} (FullRequests) is Guaranteed QoS: the scheduler reserves the whole
limit. Lower values make the Pod Burstable: it fits on a small node, may use
up to its limit when the node has room, and is evicted before Guaranteed
Pods under node memory pressure.

### `var FullRequests`

FullRequests reserves the whole limit (student sessions and warm Pods).

### `func NewKubernetesContainerService`

NewKubernetesContainerService returns a KubernetesContainerService using
the Pod's own in-cluster service account credentials. namespace is where
lab sandbox Pods are created — must match the Role/RoleBinding granting
this service account pods (create/get/list/watch/delete) and pods/exec
(create) in that namespace. profiles maps an environment image to the
ImageProfile deciding its Pod config — see profile.go and docs/labs.md
"Nested Docker labs". registry is config.LabsImageRegistry (may be empty).
validationRequests sizes the requests of validation/clean-room Pods (short-
lived build-verification and grading sandboxes); session Pods always
request sessionRequests of their limits. unschedulableGrace bounds how long a validation
Pod may stay unschedulable.

### `func (KubernetesContainerService) sessionReq`

sessionReq is the requests for student session and warm Pods: FullRequests unless configured lower.

### `func loadRestConfig`

loadRestConfig returns the in-cluster service account config when running
as a Pod, falling back to the standard kubeconfig loading rules ($KUBECONFIG,
then ~/.kube/config) when not — the same fallback kubectl itself uses. This
lets the backend run natively (e.g. on the dev host, hot-reloading outside
the cluster) against a real cluster's Kubernetes API, same as in prod,
rather than a separate non-Kubernetes runtime standing in for it locally.

### `func (KubernetesContainerService) Classify`

Classify implements ContainerRuntime — see DockerContainerService.Classify
for why this, and never the environment string's contents, is the
security boundary.

### `func (KubernetesContainerService) Start`

Start creates a Pod for the given lab session. See ContainerRuntime.Start —
readiness waiting and lab setup are the caller's, not this method's.

### `func (KubernetesContainerService) StartWarm`

StartWarm creates an unbound warm-pool Pod. See ContainerRuntime.

### `func (KubernetesContainerService) StartValidation`

StartValidation creates a validation/clean-room Pod. See ContainerRuntime.
It fails fast with ErrUnschedulable when the cluster has no room for it.

### `func (KubernetesContainerService) ExecSetup`

ExecSetup runs a lab's setup_script. Kubernetes Pod exec cannot override the
container's user, so unlike Docker this is NOT privileged — see
ContainerRuntime.ExecSetup and this type's own doc comment.

### `func (KubernetesContainerService) pullPolicy`

pullPolicy is Always when images come from a registry (the registry is the
source of truth for a rebuilt tag) and the Kubernetes default otherwise.

### `func (KubernetesContainerService) qualifyImage`

qualifyImage prepends the configured registry to a bare image name for the
Pod spec. Must run AFTER Classify/profile lookup — profiles are keyed by
the bare name from LABS_IMAGE_PROFILES, which never includes a registry.

### `func (KubernetesContainerService) startPod`

startPod creates the Pod and waits for it to run. requests sizes its resource
requests against its limits; unschedulableGrace > 0 makes the wait give up
with ErrUnschedulable (see waitForRunning).

ImageProfile.Elevated (not a non-empty Name — a resource-only profile
like the future debug-ide can be named without needing any of this)
is, by definition, the only thing requiring a RuntimeClass. Kubernetes
has no --cap-add escape hatch, so an elevated profile with no
configured RuntimeClass must hard-fail rather than silently run
unisolated on a shared node pool.

The tag (":1") is mutable: lab images are rebuilt and re-pushed under it, and
the runtime stamp a verified labset is checked against (docs/debug-labs.md B5)
comes from the image the Pod actually runs. IfNotPresent would keep a node on
a stale cached copy forever, so a registry-backed image is always re-checked.

Elevated (nested-docker) images run dockerd as root inside the
sysbox user namespace; every standard image ends in USER labuser.

The RuntimeClass (sysbox-runc/kata-containers) is the entire
isolation story here — SecurityContext stays exactly as it is for
every other lab. Do not attempt to reproduce the Docker runtime's
--cap-add flags on a shared node pool: SYS_ADMIN + unconfined
seccomp with no RuntimeClass sandbox is strictly worse than on the
single-host Docker deploy where it's at least the sole tenant of
the elevated network segment (see docs/labs.md).

Sysbox virtualizes the container's root user via its own user
namespace; without hostUsers: false the kubelet still maps the
pod to the host's root UID before sysbox ever sees it, which
defeats that isolation (see docs.k3s.io "Sysbox Runtime With
K3s"). kata-containers has no such requirement.

SizeLimit bounds the emptyDir itself; the container's own
ephemeral-storage limit makes the scheduler and kubelet eviction
both aware of the same budget (otherwise a full emptyDir just
triggers disk pressure on the node instead of a clean per-pod
limit). Without either, a student's `docker build`/image pulls
share the node's disk unbounded — see NestedContainerDiskGB.

### `func (KubernetesContainerService) createPod`

createPod creates pod. Every caller names its Pod deterministically per
attempt owner (session+reset, warm id, build id), so an existing Pod of the
same name is a leftover of an earlier, dead attempt of the same owner (its
worker crashed or was reaped before Kill ran): it is deleted and the create
retried once it is gone, instead of failing every retry with AlreadyExists.

### `func (KubernetesContainerService) waitForRunning`

waitForRunning polls until the Pod reaches phase Running with an assigned
IP, or ctx is done. With unschedulableGrace > 0 it returns ErrUnschedulable
once the scheduler has reported the Pod Unschedulable for that long, rather
than holding the caller (and its worker slot) until ctx's deadline.

### `func unschedulable`

unschedulable reports whether the scheduler marked pod Unschedulable, with
its message (e.g. "0/1 nodes are available: 1 Insufficient cpu").

### `func (KubernetesContainerService) Kill`

Kill force-deletes a Pod by name.

### `func (KubernetesContainerService) Pause`

Pause reports ErrPauseUnsupported: a Kubernetes Pod has no freezer-cgroup
equivalent exposed through the API, and the alternatives (deleting the Pod,
scaling to zero) all destroy exactly the container state pausing exists to
preserve. lab.expire_sessions treats this as "leave it running" and lets
IdleReapMinutes/expires_at close the session out instead — see
ContainerRuntime.Pause.

### `func (KubernetesContainerService) CPUPercent`

CPUPercent reports ErrStatsUnsupported: per-Pod CPU needs the cluster
metrics API, which this runtime does not depend on.

### `func (KubernetesContainerService) Unpause`

Unpause is a no-op: this runtime never pauses (see Pause above), so there
is never anything to resume.

### `func (KubernetesContainerService) Exec`

Exec runs a script inside the Pod as its default (non-root) user. Output is
bounded at MaxExecOutputBytes per stream (see boundedBuffer). exitCode is 0
on success; a remote command exit error yields the real exit code without
propagating an error value.

### `func (KubernetesContainerService) ExecStdin`

ExecStdin is Exec plus a piped stdin payload — see ContainerRuntime's doc
comment for why WriteFile uses this instead of embedding content in the
script string.

### `func (KubernetesContainerService) ExecCapture`

ExecCapture is the trusted-only, caller-capped exec (see
ContainerRuntime.ExecCapture). The caller's ctx bounds it.

### `func (KubernetesContainerService) execPod`

execPod runs command inside the named Pod's sole container via the
Kubernetes exec subresource. stdin may be nil.

### `func (KubernetesContainerService) IsRunning`

IsRunning reports whether the Pod is currently in phase Running.

### `func (KubernetesContainerService) List`

List returns every Pod whose name starts with namePrefix, for
LabCleanupHandler's orphan scan.

### `func requiresRuntimeClass`

requiresRuntimeClass is the pure decision startPod hard-fails on — pulled
out so it is unit-testable without a real Kubernetes clientset (see
profile_test.go).

### `const K8sEgressLabel, K8sEgressInternet, LabUserUID`

K8sEgressLabel/K8sEgressInternet select the internet-egress
NetworkPolicy in k8s/base/networkpolicy-labs.yaml.

LabUserUID is labuser's uid, fixed in lab-images/*/Dockerfile
(kubelet cannot verify runAsNonRoot for a non-numeric USER).

### `func podResources`

podResources is a sandbox container's limits (cpu, mem) with requests at
pct of them.

## runtime_kubernetes_resources_test.go

### `func TestSessionReqDefaultsToFull`

An unconfigured service keeps session pods Guaranteed; a configured one lowers only what it names.

## runtime_kubernetes_test.go

### `func fakeK8s`

fakeK8s returns a runtime over a fake clientset whose created Pods get
status (on create, before the tracker stores them).

### `func TestStartValidationFailsFastWhenUnschedulable`

Regression: a validation Pod the scheduler cannot place (1-node cluster out
of CPU) used to be waited on until the caller's whole deadline (15 min for a
render), holding a worker slot. It must fail fast with ErrUnschedulable and
the Pod must be deleted.

### `func TestStartValidationReplacesStalePod`

Regression: a retry of a build whose earlier attempt left its Pod behind
failed every time with AlreadyExists (Pod names are fixed per build). The
stale Pod must be replaced.

### `func TestStartWaitsOnUnschedulableWithoutGrace`

Student/warm Pods (grace 0) keep waiting for their caller's ctx: an
autoscaler may need minutes to add a node for them.

## sandbox_closer.go

### `const closeCaptureTimeout, closeCaptureConcurrency`

closeCaptureTimeout bounds the whole snapshot of one session — a slow
or wedged sandbox must never hold up closing it.

closeCaptureConcurrency bounds parallel snapshots when the reaper
closes many sessions in one tick.

### `func studentDiffScript`

studentDiffScript prints the student's tracked changes against baselineRef
followed by each untracked, non-ignored file as an added file (a new test
file is part of the fix but invisible to a plain `git diff`), capped at
MaxStudentDiffBytes. Failures are swallowed: the diff is best-effort.

### `func studentDiff`

studentDiff returns the student's changes against baselineRef (≤ 8 KB),
via a bounded, fixed-shape exec. "" when unavailable.

### `type SandboxCloser`

SandboxCloser is the one place a session's sandbox is torn down at the end
of its life: capture the student's diff for the debrief, then kill. Every
close path (Finish, the request-time deadline check, the lab.expire_sessions
reaper) goes through it so none can skip the capture. It needs only the
repo and runtime, so the background job can build its own.

### `func (SandboxCloser) SnapshotAndKill`

SnapshotAndKill captures (bounded, best-effort: failures are logged and
never block) and then kills the session's sandbox. Call it BEFORE marking
the session closed — a paused sandbox is resumed to be read.

### `func (SandboxCloser) SnapshotAndKillAll`

SnapshotAndKillAll runs SnapshotAndKill over sessions with bounded
concurrency (the reaper can close many per tick).

### `func (SandboxCloser) Snapshot`

Snapshot stores the student's diff vs the scenario baseline (bounded,
best-effort). Only lab-kind sessions (pinned variant) have one. Callers that
must commit the close before killing (EndSession) call this, then kill.

## sandbox_closer_test.go

### `func TestStudentDiffScriptIncludesUntrackedFiles`

The debrief diff must show new (untracked) files such as the regression
test the student wrote, not only edits to tracked files.

## servable_db_test.go

### `func TestStartSession_RefusedForUnservableBundleCourse`

A bundle course without a verified active release (its release was yanked)
takes no new lab sessions, while a session that was already running keeps
its row untouched (invariant: yank never kills in-flight learner work).

The course becomes a bundle course with nothing verified active.

### `func TestStartSession_PinsReleaseAndEnforcesTenantImages`

A session on a bundle course is pinned to the release active at start, and a
tenant (org-namespaced) release may only run platform images.

The pin is written by CreateSession from the release servable.Resolve returns.

## service.go

### `type VerifyResult`

VerifyResult is the payload returned to the caller after a task verify attempt.

### `type RepoPreparer`

RepoPreparer is the optional dependency behind the Batch 3 lab-container
auto-clone hook — satisfied by *gitlab.Service, nil when GitLab isn't
configured for this deploy. Defined here (in labs, the consumer) rather
than imported from internal/gitlab, the same nil-safe-optional-dependency
shape assessment.New's SandboxRuntime param already uses: PrepareLabRepo
returns an empty script with a nil error to mean "skip, nothing to clone"
(no project_team_id on the session, no GitLab connection for this user,
GitLab not configured at all, etc.) — that is not an error, only a
non-nil error is. The returned script is run verbatim via the session's
own container.Exec.

### `type Service`

closer snapshots (student diff) then kills a sandbox on every close path.

labJWTSecret is LAB_TOKEN_SECRET — a secret distinct from JWT_SECRET
that MintWSToken signs WS tokens with and that keys
DeriveContainerCredential. labproxy holds it, so it must never be able
to forge login tokens.

snippetLimiter/snippetDailyLimit meter POST /api/labs/run per user per day.

freePoolMax caps concurrent hosted sessions started by free-tier
individuals (LABS_FREE_POOL_MAX_CONCURRENT); 0 disables the cap.

aiProvider backs RequestHint (hint.go) — the generic lab hint endpoint
(docs/labs.md "AI Integration" § Hint System).

bundleStore is the private object store lab-kind (docs/debug-labs.md)
workspace/grader bundles are uploaded to and downloaded from — never
the public storageClient every other feature uses (see
storage.PrivateStore's doc comment). nil when MinIO isn't configured;
every lab-kind path checks for that and fails clearly rather than
nil-panicking.

gradeTimeout is LABS_GRADE_TIMEOUT: the whole clean-room Check budget
(0 = derive from the per-mode constants).

### `func NewService`

NewService wires up the labs service. coursesSvc completes the course module
wrapping a lab (if any) once its session finishes — see VerifyTask.
repoPreparer may be nil (GitLab integration not configured for this
deploy) — see RepoPreparer's own doc comment. notifSvc backs
notifyRepeatedProvisionFailures (owners/admins of the org that OWNS the lab,
in-app + email on a lab's provisioning circuit breaker tripping; for a
platform lab started from another org that is the owning org, the only one
able to fix its image or setup_script). entitlementsSvc backs the
individual-tier lab_sessions_concurrent/lab_hours quota checks in
StartSession and the usage accrual in RecordSessionContainerUsage(Batch).
jwtSecret is LABPROXY_JWT_SECRET — see Service.labJWTSecret's doc comment.
aiProvider backs RequestHint — see Service.aiProvider's doc comment.

### `const WSTokenType`

WSTokenType is the wsTokenClaims.Type value labproxy requires. labproxy
and the main API share LAB_TOKEN_SECRET (distinct from JWT_SECRET) with only the Issuer string distinguishing a lab WS token from
a main-app access token — a config slip that points both processes at the
same issuer string would otherwise make an ordinary login token pass
validateWSToken. A dedicated `typ` claim, checked in addition to Issuer,
closes that gap: it's a value that only ever appears on a token minted by
MintWSToken, never on any other token type this codebase issues.

### `const WSTokenKeyPrefix`

WSTokenKeyPrefix keys the Redis registry of live WS tokens; must match
cmd/labproxy wsTokenKeyPrefix.

### `type wsTokenClaims`

wsTokenClaims is the JWT payload issued by MintWSToken.

### `func (Service) StartSession`

─── StartSession ─────────────────────────────────────────────────────────────

StartSession provisions a new lab session for the given user. Idempotent: a
non-empty idempotencyKey causes a duplicate request to return the original
session, but ONLY while that session is still non-terminal — see the
idempotency-key check below for why a terminal hit falls through to a
fresh start instead of being returned. When an active session already
exists for the same user+lab, the existing session is returned rather than
an error.
moduleID, when non-nil, is the course_modules placement the student
launched this session from — recorded on the session so completion
resolves back to THIS placement (see finalizeTaskPass). Library "try"
starts and the standalone /api/labs/{labID}/sessions caller pass nil.

1. Load lab. A course placement (moduleID, already validated by the
handler to link to this lab in the caller's org) or an instructor
library "try" (isTest) may use a platform-visible lab owned by another
org; the standalone path stays same-org only.

2. Require a published version before allowing session starts.

2b. Work from the config frozen on the published version: lab_definitions
is only the current copy a later release overwrites. The release and the
version are re-read together under lock inside the transaction below.

3. Check idempotency key — return the existing session if present AND
still non-terminal. The cached session ID lives for 10 minutes
(matching typical client retry/backoff windows), but a session's own
lifecycle is usually much shorter than that: it's entirely possible to
start, finish, and end a short lab well within the same 10-minute
window. Returning a completed/expired/failed session here would hand
the caller a dead container_id it can never reconnect to — the
idempotency cache exists to dedupe an in-flight start, not to resurrect
one that already ran its course. A terminal hit clears the stale key
and falls through to provisioning a genuinely new session instead.
Namespaced by org and user so a guessed key can never resolve to another
user's session.

Session is terminal, or the row is simply gone — either way the
cached ID no longer points at anything worth returning.

4. Load org config (falls back to platform defaults on missing row).

4c. Circuit breaker: refuse new sessions for a lab that's been failing
to provision repeatedly (broken image/setup_script) instead of letting
every student's retry burn another doomed container on the Docker
host. Instructor test sessions bypass this — that's exactly how the
instructor is expected to diagnose and fix the lab.

4d. Pluggable lab kinds (backend/internal/labkinds): pin one of the
build's verified variants, deterministically per (user, lab), so the
insert below records it atomically with the session row.

5. Advisory lock + concurrency checks + insert — all in one transaction.

Hold a transaction-scoped advisory lock keyed on the org. Any concurrent
StartSession call for the same org blocks here until the first commits.

4b. Pin the published version and the active release together (see
pinStart), then apply the image rules to the config being pinned.

A tenant bundle may only run platform images (labimages), whatever the org's own allowlist says.

Individual-plan quota: how many *distinct* labs this user may run
at once. Defaults to 1 (the org-account behavior below, and every
account before pricing tiers existed) unless the account is an
individual account (see entitlements.Service.ResolveAccount) whose
tier grants more — see docs/entitlements.md §2's Individual matrix
("2 sessions at once" / "3 sessions at once" for Plus/Pro).

Monthly lab-hours quota — pre-flight only: the real duration
isn't known until the session ends (RecordSessionContainerUsage
accrues it there). Org accounts have no lab_hours row (org
tiers keep their existing org_lab_config caps instead), so
this is skipped entirely for them.

Starting the same lab again is still allowed below (it resumes the
existing session) — this only blocks starting *distinct* labs
beyond concurrentLimit while they're active.

Return the existing active session if one is found — no error for the caller.

Free-pool cap: bounds what the free tier can cost on a fixed lab host.
After the resume path above so a free user can always return to their
own running session; the org advisory lock held here serialises the
count with the insert below.

Own connection: tx rolls back on this return. Best-effort, it
feeds the queue-wait metric only.

expires_at is the HARD wall-clock deadline described in docs/labs.md:
min(lab.max_duration, org.max_session_duration). Using the org cap
alone (the previous behavior) let every lab run for up to the org's
full 120-minute ceiling regardless of what the instructor actually
configured — a 30-minute lab silently held its container 4x longer
than intended.

Only mission-mode sessions wait for a Start press; every other session
counts as started from creation.

Unique index fired concurrently — fetch the winner.

6. Persist idempotency key for 10 minutes.

7. Code-type labs need no container — mark running immediately.
   All other types provision a Docker container asynchronously.

### `func (Service) pinStart`

pinStart resolves, inside the start transaction, the task version and the
bundle release a new session is pinned to. A shared advisory lock on the
course (the one Activate takes exclusively) plus FOR SHARE on the lab and
course rows makes the pair one consistent read: an activation either
committed before it or waits until this transaction ends, so a session never
pairs release N's version with release N+1's course. A yanked release is
refused by servable.Resolve here and, for the race that remains, by the
lab_sessions trigger (which reads the release FOR SHARE). The returned lab
carries the pinned version's config.

### `func (Service) provisionContainer`

provisionContainer runs in a goroutine. It acquires a sandbox — pre-warmed
from the pool when one is available, cold-started otherwise — applies the
lab's own layer to it, records the coordinates in the DB, and publishes a
readiness event via Redis.

Both acquisition paths converge on the SAME preparation step. That is the
point of the design: a warm sandbox and a freshly started one are the same
generic container by the time prepareLabEnvironment sees them, differing only
in who already paid the image's boot cost. Keeping one preparation path is
what stops warm-claimed and cold-started sessions from drifting into subtly
different environments — the failure mode that makes a pool bug reproduce for
one student in twenty and nobody else.

ProvisionTimeoutSeconds bounds the container work only. Everything that
REPORTS the outcome stays on the caller's uncancelled ctx: reporting on
provisionCtx meant that whenever provisioning ran out its budget,
fail()'s UpdateSessionFailed and its "failed" publish BOTH returned
"context deadline exceeded" — so nothing reached the SSE stream
WaitForReadiness holds open for the browser, the row stayed
'provisioning', and the student's launch spinner hung with no signal at
all until the reaper flipped it ProvisionReapGraceSeconds later. A
timeout must never be able to suppress the report of its own expiry.

Only a broken lab counts toward the repeated-failure alert, not a full node.

The sandbox is unusable and unclaimable by anyone else — it is
already bound to this session's row — so remove it rather than leave
it for the orphan sweep.

### `type startSteps`

Times each part of a sandbox start and writes them as one `labs: sandbox started` log line, which
scripts/lab-start-report.sh reads back from Loki: keep the message and the `<step>_ms` names in step with that script.
ponytail: a log line, not a column, so step history is as long as log retention (7 days live) and failed starts are not
timed; add a jsonb column on lab_sessions if longer history is needed.

### `func provisionFailure`

provisionFailure maps a provisioning error to the session's end reason and the text stored with it. A
sandbox the cluster had no room for gets the student-facing NoCapacityMessage; anything else keeps its detail.

### `func (Service) acquireSandbox`

acquireSandbox returns a running, image-ready sandbox for the session: a
claimed warm one when the pool has a live container of this image, otherwise
a freshly started one waited through its readiness probe.

It does NOT apply anything lab-specific — see prepareLabEnvironment.

Warm-pool fast path. Only first provisions (reset_count 0) qualify: a
reset means "give me a clean sandbox", and a reset user already waited
once. Images flagged SkipPreWarm are never in the pool at all, so asking
is pure latency.

A pool read failing must not fail the session — cold start is
always a correct fallback, just slower.

A warm container is created long before any session (and
so any session_id to derive a credential from) exists —
see writeTTYDCredential's doc comment — so this claim is
the earliest point it can be set. Failing the credential
write is treated the same as a spoiled container: a
session must never run against a sandbox whose ttyd
might still be reachable unauthenticated.

Alive-but-not-ready counts as spoiled too: something inside
died while the container idled in the pool, and waiting on
it would cost the student more than the cold start they
were spared.

Written before WaitContainerReady: readiness (ReadinessProbePath) never
depends on ttyd, but entrypoint.sh refuses to start ttyd at all until
this file exists (see writeTTYDCredential), so setting it as early as
possible minimizes how long the container sits with no terminal
listener yet.

### `func (Service) prepareLabEnvironment`

prepareLabEnvironment applies the one thing that makes a generic sandbox this
lab's sandbox: its setup_script, which the content pipeline has already
prefixed with a heredoc write per starter file (see
contentpipeline/generator.buildSetupScript).

This runs at CLAIM time, not at warm time. That single move is what lets one
pool serve every lab sharing an image: what a warm container pre-pays is the
image's boot, which is identical for all of them, while the lab's own layer
is cheap (file writes and an assertion or two) and belongs to whichever
session actually turns up.

A setup failure is fatal to the session by design — a lab whose starter files
did not land is a broken lab, and handing the student a terminal into a
half-prepared sandbox wastes their attempt on a problem that is not theirs.

A lab kind's pristine workspace bundle lands first, so its setup_script
(readiness probe etc.) runs against the seeded workspace.

### `func (Service) notifyRepeatedProvisionFailures`

notifyRepeatedProvisionFailures checks whether labID has crossed
ProvisionFailureCircuitBreakerThreshold failures within
ProvisionFailureCircuitBreakerWindow and, if so, notifies the org's
owners/admins (in-app + email) so a broken lab image or setup_script gets
human attention instead of silently eating every student's attempt.
Called from two places — StartSession's circuit-breaker gate (a session
was just refused) and provisionContainer's failure path (a session just
failed) — both pass context.Background() since neither wants the
notification's own success to depend on (or block) the caller's request
lifecycle. DedupeKey is bucketed to one email per admin per window, so a
lab hammered by retries for hours doesn't re-notify on every single
failure — notifications.Service's UNIQUE(user_id, dedupe_key) does the
collapsing, no extra state needed here.

### `const repoCloneTimeoutSec`

repoCloneTimeoutSec bounds how long the auto-clone script may run inside
the container before runRepoClone gives up and marks the session
repo_clone_status='failed' — a slow or hung clone must never block the
student from getting a working terminal (the "ready" publish still fires
right after this returns, on both provisionContainer paths).

### `func (Service) runRepoClone`

runRepoClone is the Batch 3 lab-container auto-clone hook: if a
RepoPreparer is configured, ask it for a clone script and run it inside
the session's own container before the student ever sees it. A nil
RepoPreparer, an empty script (RepoPreparer's own "nothing to clone"
signal — no project_team_id on this session, no GitLab connection for
this user, etc.), or a script that fails to run all record
repo_clone_status accordingly but never fail the session itself — per
kind-herding-cookie.md §5, a broken clone must still hand the student a
working terminal.

Bound the exec itself here rather than inheriting whatever budget the
caller had left: repoCloneTimeoutSec is enforced by a `timeout` inside
the container, which does nothing if the docker exec never returns at
the CLI level. The surrounding status writes deliberately stay on ctx
so a clone that does blow this budget still records why.

### `func (Service) GetSession`

─── GetSession ───────────────────────────────────────────────────────────────

GetSession loads a session and its task completions. The user_id check in
GetSession enforces IDOR protection.

### `func (Service) ListActiveSessions`

─── ListActiveSessions ────────────────────────────────────────────────────────

ListActiveSessions returns the user's currently active lab sessions across
all labs, so the frontend can show a persistent resume/end surface that
survives a page refresh or a fresh login.

### `func (Service) MintWSToken`

─── MintWSToken ──────────────────────────────────────────────────────────────

MintWSToken issues a short-lived JWT for authenticating the WebSocket
connection to the in-browser terminal. The token is stored in Redis so the
terminal proxy can verify it independently.

Minting a WS token is the one action guaranteed to happen before every
terminal (re)connect and every preview (re)load — the frontend always
calls this to get a fresh token first (tokens are 5-minute JWTs; see
use-lab-terminal.ts / use-lab-preview.ts). That makes it the natural,
single place to resume a paused container: by the time the client
dials labproxy, the session is already 'running' and the container is
already unpaused, so labproxy itself never needs Docker/K8s API access
to do this — see cmd/labproxy's proxy.go/preview.go, which now just
reject a still-paused session rather than attempting their own resume.

requireSessionLive alone also accepts 'provisioning' (no container yet
— nothing for the proxy to dial); the pause branch above only advances
'paused' to 'running', so anything still not 'running' at this point
(i.e. 'provisioning') is rejected explicitly rather than handed a token
for a container that doesn't exist.

Stored so labproxy can verify the token independently — a second
factor alongside the JWT signature, checked on every WS upgrade and
preview request (see cmd/labproxy's validateWSToken callers). The
session's DB status is still the authoritative revocation source (an
ended session's WS connections and preview requests are rejected the
moment status leaves 'running', regardless of token validity) — this
registry additionally lets a single leaked token be revoked with one
DEL, without waiting on or affecting the session it belongs to.
A token that cannot be registered would be rejected by labproxy anyway, so
fail the mint instead of handing out a token that can never connect.

### `func (Service) EndSession`

─── EndSession ───────────────────────────────────────────────────────────────

EndSession terminates an active session — the student's "Finish" (or an
abandon). It computes whether all required
(non-optional) tasks were passed and marks the session completed or expired
accordingly, always with end_reason 'user_ended'.

Concurrency (#552): inside one tx it locks the row (LockSessionStatus),
re-checks the status (ErrSessionTerminal if verify, an expiry/idle job or
the provisioning sweep ended it first) and counts passed tasks on the tx,
so the decision and the write see the same state. Snapshot and container
kill run after commit so slow runtime calls never hold the row lock; the
container stays alive until then because every other closer now skips a
terminal row.

Load the frozen task list from the pinned version to compute required tasks.

Lab kinds capture the student's diff for the debrief while the sandbox
is still alive — it is killed right after this.

completed_at is now committed (for the completed branch; the expired
branch has none, so the usage query falls back to now() — see
RecordSessionContainerUsage), so the billed duration is accurate as of
this point.

### `func (Service) ResetSession`

─── ResetSession ─────────────────────────────────────────────────────────────

ResetSession clears all task completions and zeroes the session score,
consuming one of the lab's allowed resets. For container-backed lab types
this ALSO re-provisions the container (docs/labs.md: "staged: new
container healthy before old is killed") — a student's polluted
filesystem/services otherwise survive a "reset" untouched, since every
task's verification_script checks real container state. Code labs have no
container to touch and only reset the scoreboard.

### `func (Service) resetCodeSession`

resetCodeSession is ResetSession's path for code labs: no container
exists, so only the scoreboard resets.

### `func (Service) resetContainerSession`

resetContainerSession is ResetSession's path for terminal/guided/
playground/sandbox labs. Staged: the replacement container is started and
confirmed BEFORE any DB state changes — a start failure here leaves the
student's existing container, progress, and score completely untouched
(returns ErrResetFailed; the reset attempt simply didn't consume anything).
Only once the replacement is healthy does one transaction atomically wipe
task completions/score and swap the session onto the new container's
coordinates; the old container is killed only after that swap is durable.

Named "mindforge-lab-{sessionID}-{newResetCount}" — distinct from the
current container's "-{session.ResetCount}" name, exactly the
collision this suffix scheme exists to avoid (docs/labs.md).

Same two-step every other provisioning path uses: wait for the image,
then apply the lab. A reset that skipped either would hand the student a
sandbox subtly unlike the one they started with.
Same credential-before-anything-waits ordering as acquireSandbox's
cold-start path — a reset's replacement container is a cold start in
every respect that matters here (see writeTTYDCredential).

The new container is authoritative in the DB from this point — only
now is it safe to remove the old one.

Fresh container, fresh clone — the same auto-clone hook StartSession
runs, so a reset student's repo starter state matches a first-time
session's instead of staying permanently empty after their first reset.

### `func (Service) swapResetContainer`

swapResetContainer runs the DB half of a staged reset in one transaction:
wipe task completions, zero the score, and point the session at the new
container's coordinates (incrementing reset_count, clearing any pause).

### `func (Service) VerifyTask`

─── WaitForReadiness ────────────────────────────────────────────────────────

─── VerifyTask ───────────────────────────────────────────────────────────────

VerifyTask is the public entrypoint for both lab families. It performs the
checks and bookkeeping shared by every lab type (IDOR/status check, rate
limit, pinned-snapshot lookup, completion-row upsert, atomic attempt
increment, lab lookup), then dispatches on lab.LabType to the code-runner
path (Piston) or the container-exec path (docker exec inside the session's
already-running container).

1. IDOR + status check. Paused is allowed here (not just running): a
   container-lab session may be paused when the student comes back to
   verify — verifyContainerTask resumes the container before exec'ing
   into it. Code labs never reach a paused status today, so this is a
   no-op widening for that path.

requireSessionLive alone also accepts 'provisioning' (no container/
executor ready yet); verification needs one of the two live-and-ready
states.

2. Rate-limit per (session, task): one attempt every VerifyRateLimitSeconds.

3. Load the pinned task snapshot for this session.

4+5. Completion-row upsert + atomic attempt increment (shared with
SubmitAll's batch loop).

Load the lab once so both branches can dispatch on lab_type and, on
pass, resolve hint penalty / module-completion wiring without a second
fetch inside the branch itself.

### `func (Service) bumpTaskAttempt`

bumpTaskAttempt ensures a completion row exists for the task (idempotent
upsert) and atomically increments its attempt counter, returning the new
attempt count. Shared by the single-task verify path and SubmitAll's batch.

### `func (Service) verifyCodeTask`

verifyCodeTask verifies a code-lab task by running the student's code
through Piston, executed under the lab's own authoritative language
(never a client-supplied value — see HandleVerifyTask).

Execute: concatenate student code + verification harness into one file.

### `func (Service) verifyContainerTask`

verifyContainerTask verifies a terminal/guided/playground-lab task by
running task.VerificationScript inside the session's already-running Docker
container via `docker exec`. A playground lab has no tasks to verify per
docs/labs.md, so in practice this path only fires for terminal and guided
labs; the ContainerID nil-guard below is defense-in-depth for an otherwise
unreachable state (a running/paused non-code session with no container).

The in-container `timeout` is the real cap; the context deadline is a
backstop (exec transport hang) so a verifier can never pin the request.

### `func (Service) acquireCooldown`

acquireCooldown is the single SetNX rate limit every labs endpoint uses: it
claims key for window, or returns a *RateLimitedError carrying the key's
remaining TTL. Fails CLOSED on Redis errors (audit M-13): the cooldown is
the abuse brake for exec-backed endpoints, so an outage must not remove it.

### `func (Service) requireSessionLive`

requireSessionLive is the shared precondition for every session-touching
endpoint: the session must be non-terminal AND still within its hard
expires_at deadline. Checking status alone (the previous behavior) left a
window of up to one minute — the lab.expire_sessions cron interval —
during which a session past its deadline still looked "running" to every
request-time check, so verify/exec/terminal traffic kept working well
past the wall-clock cap docs/labs.md calls HARD. A session found expired
here is closed out immediately (container killed, status flipped, exactly
what the reaper would have done) so this and every subsequent request see
consistent state right away instead of waiting for the next tick.

This is the one call site every session-touching endpoint funnels
through (verify, file ops, run/submit, ws-token mint, reset) — the
natural single place to bump the idle heartbeat. The lab proxy's
own 5s WS heartbeat previously was the ONLY writer of
last_active_at, so a student editing files in the sandbox IDE with
the terminal tab closed, or any code-type lab (no WS at all), read
as idle and got paused/reaped mid-work. Best-effort: a failed
heartbeat write must never fail the request it's riding along with.

Snapshot + kill first (bounded, never blocks the close), then close.

A CompleteOnFinish session whose required tasks passed closes as
'completed' (repo decides); everything else is 'expired'. The caller
gets a distinct error for each so the client can tell them apart.

### `func (Service) ensureContainerResumed`

ensureContainerResumed guards every container-touching session operation
(verify, file read/write/rename/delete, validate, resources) against a
nil container and a paused container. A paused container can't be exec'd
into — docker exec would hang against a suspended process tree — so this
resumes it first, mirroring the same unpause + status-flip the lab proxy
performs on WS reconnect (docs/labs.md, "Verify on a paused container").
Mutates session.Status in place on resume so callers see the live value
without a second fetch.

Folds the just-ended pause into the cumulative paused_seconds cost
counter and clears paused_at — see migration 011's column comment.

### `func (Service) finalizeTaskPass`

finalizeTaskPass is the shared success tail for both verification paths,
extracted verbatim from the pre-dispatcher VerifyTask body: mark the task
passed and update the session score inside one transaction, then — guarded
by a row lock so two concurrent verifies can't both flip the session — check
whether every non-optional task in the pinned snapshot is now passed and, if
so, mark the session completed. The embedding course module is completed
non-fatally outside the transaction (the lab session itself is already
committed by that point).

Full-completion check: SELECT FOR UPDATE guards against two concurrent verifies
both flipping the session to completed.

Query via tx, not s.pool: this must see the MarkTaskPassed row just
written above in this same uncommitted transaction, which a separate
pool connection would not observe yet.

Completion policy: most labs complete the instant the last required
task passes; CompleteOnFinish kinds only record it (the session stays
active for the optional write-up until Finish/deadline) but the course
module is still credited now so progress and unlocks aren't delayed.

UpdateSessionCompleted no longer takes a score to write — it
RETURNs the row's current value instead. MarkTaskPassed above
already did `score = score + scoreAdded` atomically in this same
transaction; writing session.Score+scoreAdded here (the caller's
in-memory snapshot, taken whenever the request started) used to
silently clobber whatever a concurrent verify for a different task
had just added, since the FOR UPDATE lock above is taken AFTER
MarkTaskPassed's write, not before it.

Complete the placement module this session was actually launched from
(non-fatal: the lab session itself is already committed above).
session.ModuleID — set at StartSession from the course_modules row the
student clicked "Launch Lab" on — is authoritative: it's what makes one
published lab placed in two different courses complete the right
module in each, instead of always completing lab.ModuleID (the single
legacy module_id column on lab_definitions itself). A session with no
ModuleID (library "try", or a pre-migration session still in flight)
falls back to the lab's own legacy module_id/course_id when present;
standalone labs with neither are skipped — there is no module to
complete.

A placement's course is the module's own course, not the lab's
authoring course — a library-placed lab lives in a different one.

### `const waitForReadinessDeadline`

─── WaitForReadiness ────────────────────────────────────────────────────────

waitForReadinessDeadline hard-bounds one SSE connection. Provisioning
itself is bounded by ProvisionTimeoutSeconds and the stuck-provisioning
reaper by that plus ProvisionReapGraceSeconds — this adds its own margin on
top so a client that's still connected genuinely gets an answer (or a
clean disconnect) rather than the handler goroutine running forever on a
status this loop never learns has gone terminal.

### `func (Service) WaitForReadiness`

WaitForReadiness streams Server-Sent Events until the session leaves
'provisioning' — for any reason. It subscribes to a Redis channel
published by the provisioning goroutine and polls the DB every 2 s as a
fallback in case the pub/sub message was missed. Terminating only on
'running' or 'failed' (the previous behavior) left every OTHER terminal
status — 'completed'/'expired'/'terminated_abuse', reachable if a session
is reaped or ended while still being waited on — stuck polling the DB and
holding a Redis subscription open for as long as the client stayed
connected; waitForReadinessDeadline below is the hard backstop for that
same reason. Every non-'running' terminal status reports "failed" to the
client: the wire protocol (and every current frontend listener) only
distinguishes ready/failed, and "session ended without ever becoming
ready" is accurately a failure to become ready from the waiting client's
point of view.

terminalEvent reports the SSE event for a session status, and whether
the wait is over. Non-terminal ('provisioning') keeps the loop going.

Fast path: session may already be terminal before we even subscribe.

### `func (Service) imageAllowed`

imageAllowed applies the org's image allowlist. An image whose
ImageProfile.RequiresOrgAllowlist is true (see ContainerRuntime.Classify —
nested-Docker images today) is never a platform default — it requires an
explicit allowed_images entry regardless of how large that list otherwise
is. For an ordinary image, an empty allowed_images list means "no
restriction"; a non-empty list restricts to it.

### `func (Service) CheckImageAllowed`

CheckImageAllowed returns ErrImageNotAllowed when orgID's allowlist would
refuse to start a session on image, so placing such a lab in a course fails
up front instead of at a student's first launch.

## service_files.go

### `const WorkspaceDir`

labWorkdir is the fixed directory inside every terminal/guided lab
container where starter files are written (see the fixture generator's
setup_script heredocs) and where students create/edit/delete their own
files. It matches lab-images/lab-k8s's labuser home layout.
WorkspaceDir is where a lab's starter files land and where the student's terminal opens.

### `type LabFileEntry`

LabFileEntry is one row of a ListFiles response.

relative to labWorkdir, forward-slash separated

"file" or "dir"

### `type ValidateResult`

ValidateResult is the response shape for ValidateFile.

### `func resolveWorkdirPath`

resolveWorkdirPath validates a client-supplied relative path and returns
it cleaned, guaranteeing it can never resolve outside labWorkdir once
joined. Rejects: empty paths, absolute paths, and any ".." segment that
would traverse above labWorkdir (including via "." segments or repeated
slashes designed to obscure the traversal).

### `func containerPath`

containerPath joins a resolveWorkdirPath-validated relative path onto
labWorkdir for use inside a container-exec'd shell command.

### `func hasKubectl`

hasKubectl reports whether a lab's environment image bundles kubectl and a
local cluster (see docs/labs.md: "mindforge/lab-k8s — kubectl, minikube").
Every other environment (mindforge/lab-docker, lab-node-web, lab-linux,
piston:*, ...) is a plain container with no cluster to query — ValidateFile
and GetResources are meaningless there and must be gated on this rather
than attempted unconditionally.

### `func shellQuote`

shellQuote wraps s in single quotes for safe embedding as one shell
argument, matching the escaping ContainerService.Start/Exec already use
for setup_script/verification_script bodies.

### `func (Service) loadRunnableSession`

loadRunnableSession is the shared precondition for every file-ops method:
IDOR-checked session lookup, expiry/status check + idle-heartbeat bump
(requireSessionLive), and paused-container auto-resume — the same
sequence VerifyTask's dispatcher and verifyContainerTask already apply to
verification.

requireSessionLive alone would also accept 'provisioning' (no container
yet) — file ops need a container to exec into, so narrow further here
rather than let a nil-container case surface as a generic 500 out of
ensureContainerResumed's guard.

### `func (Service) ListFiles`

─── ListFiles ────────────────────────────────────────────────────────────────

ListFiles returns every file and directory under the session's workdir.

`find -printf` is GNU-only — lab images built on Alpine/BusyBox (e.g.
mindforge/lab-docker) reject the flag outright ("unrecognized: -printf"),
so every call failed on those images. `-mindepth` and a `while read`
loop are POSIX/BusyBox-safe and work identically on GNU find.

### `func (Service) ReadFile`

─── ReadFile ─────────────────────────────────────────────────────────────────

ReadFile returns the content of a file under the session's workdir.

### `func (Service) WriteFile`

─── WriteFile ────────────────────────────────────────────────────────────────

WriteFile creates or overwrites a file under the session's workdir with
content, creating any missing parent directories.

Content travels over stdin, never embedded in the command string. The
old heredoc body (`cat > FILE <<'EOF' ... EOF`) put student content
directly into the script text: a quoted heredoc delimiter disables
shell *expansion* ($VARS, backticks) but not the delimiter itself — a
file containing a line reading exactly "MF_LABFILE_EOF" closed the
heredoc early, truncating the file and running the remainder of that
line as a shell command. Piping via ExecStdin has no delimiter to
collide with (script itself contains only the already-shellQuote'd
dir/file paths, never content) and no host execve() argument-length
ceiling to hit either — content this size would already have exceeded
Linux's ~128KB single-argv-string limit if embedded, which a base64-
in-argv version of this fix would still have hit for any file above
roughly 90KB.

### `func (Service) CreateDirectory`

─── CreateDirectory ────────────────────────────────────────────────────────

CreateDirectory makes an empty directory (and any missing parents) under
the session's workdir.

### `func (Service) RenameFile`

─── RenameFile ───────────────────────────────────────────────────────────────

RenameFile moves a file from one path to another within the session's
workdir, creating any missing parent directory for the destination.

### `func (Service) DeleteFile`

─── DeleteFile ───────────────────────────────────────────────────────────────

DeleteFile removes a file (or empty/non-empty directory) under the
session's workdir.

### `func (Service) ValidateFile`

─── ValidateFile ─────────────────────────────────────────────────────────────

ValidateFile runs `kubectl apply --dry-run=server` against a manifest file
already in the session's workdir, validating it against the real
apiserver schema without applying it. stdout/stderr are always returned
(regardless of exit code) so the student sees kubectl's real error text.

### `func (Service) GetResources`

─── GetResources ─────────────────────────────────────────────────────────────

GetResources runs a broad `kubectl get -A -o json` across the resource
kinds a student is likely to have created in this lab and returns the raw
JSON verbatim. Refresh-on-demand only — no watch/stream — matching the
plan's "don't over-engineer" scope for the resources panel.

## service_grade.go

### `const DefaultCleanRoomMaxConcurrent, MaxCapturedWorkspaceBytes, cleanRoomQueueWait, ...`

─── Clean-room grading (docs/debug-labs.md §4) ──────────────────────────────

A Check never runs hidden tests inside the student's own container. It
starts a SEPARATE short-lived sandbox from the same image, seeds it with
the pristine workspace bundle, overlays ONLY the student's editable
regular files (protected paths and .git are never copied), streams the
grader bundle in, runs grade.sh there, and destroys the sandbox. Hidden
tests/fixtures therefore never exist in the student's container, and
tampering with runners, Postgres, or extensions in their own container
cannot influence grading.

DefaultCleanRoomMaxConcurrent bounds simultaneous clean-room grader
sandboxes per API replica (each is a full 2 CPU / 2 GB sandbox) unless
LABS_CLEANROOM_MAX_CONCURRENT says otherwise (SetCleanRoomMaxConcurrent).
It is per-PROCESS on purpose: it protects this node's CPU/memory, which
only this process can account for. It is NOT the org-wide verification
cap: that one is global, a Redis semaphore in labbuild
(LAB_VERIFY_PARALLEL_PER_ORG).

MaxCapturedWorkspaceBytes caps the student-workspace tar pulled out via
ExecCapture (16 MB — the same cap builder jobs use).

### `var cleanRoomSem`

cleanRoomSem is deliberately per-replica, not a Redis semaphore: it protects
THIS node's container runtime/CPU from concurrent clean-room sandboxes, so
N replicas each running the per-process cap is the intended capacity.

### `func SetCleanRoomMaxConcurrent`

SetCleanRoomMaxConcurrent sizes the per-process clean-room cap from
LABS_CLEANROOM_MAX_CONCURRENT. Call once at startup, before anything grades.

### `type GradeCheck`

GradeCheck is one named check in grade.sh's JSON output. Message is
author-written text only — never test source or expected values.

### `type GradeResult`

GradeResult is grade.sh's stdout contract.

Build-verification diagnostics, never serialized to students: how long
the sandbox took to start and be seeded, and the grader's stderr tail.

### `func parseGradeResult`

parseGradeResult decodes grade.sh's JSON output. Anything that is not the
contract is an error (callers treat it as a failed grade, never a pass).

A pass claim must be backed by every check passing.

### `func (GradeResult) failureText`

failureText renders the student-facing failure feedback: failing check
names with their author messages only.

### `func protectedPaths`

protectedPaths lists the manifest's file paths (sorted, stable).

### `func editableTarScript`

editableTarScript builds the fixed script that tars the student's editable
regular files (no symlinks, no .git, no dependency/cache dirs, no protected
paths). Paths come from the pristine bundle's manifest, never the student,
and are shell-quoted regardless.

### `func (Service) captureEditableWorkspace`

captureEditableWorkspace pulls the student's editable files out of their
container as a tar.gz via the trusted ExecCapture.

### `type GradeTarget`

GradeTarget identifies what a clean-room run is graded on behalf of.

sandbox image (the lab's environment)

org the validation seconds are metered against

triggering session ("" = build verification, metered without a session)

whole-run deadline; 0 = derived from the per-mode constants

AfterGrade, when set, runs once after every mode has been graded and
before the sandbox is destroyed. Build verification uses it to capture the
broken app's real log/traceback. Its error is logged, never fatal.

### `const stderrTailBytes`

stderrTailBytes bounds the grader stderr kept per result for reports.

### `func (Service) GradeInCleanRoom`

GradeInCleanRoom grades one mode in a throwaway sandbox. Reusable by the
build-verification jobs, which pass their own editableTar (e.g. the
reference fix or a cheat) instead of a student's.

### `func (Service) GradeModesInCleanRoom`

GradeModesInCleanRoom runs several modes against ONE clean-room sandbox
(a Check covers symptom+regression+student-test with a single start).

### `func GradeModesInSandbox`

GradeModesInSandbox is the clean-room grade itself: a throwaway sandbox
seeded with the pristine workspace then the overlay, every mode graded, the
sandbox killed. No concurrency cap and no metering (Service.GradeModesInCleanRoom
adds both); used directly by offline tooling (`coursegen blocks verify`).

Pristine first, then the student's overlay — order is load-bearing.

A canceled/expired context can surface as exit=1 with empty output
and no error; that is an interrupted grade, never "unusable output".

### `func gradeInterruption`

gradeInterruption maps a finished grading context to a typed, retryable error.

### `func newGradeSeed`

newGradeSeed returns a crypto-random per-Check seed.

### `func (Service) acquireGradeCooldown`

acquireGradeCooldown enforces the per-session grade cooldown; returns
a *RateLimitedError (Is ErrRateLimited) while cooling down. Fails open on Redis errors.

### `func (Service) releaseGradeCooldown`

releaseGradeCooldown clears the cooldown after an infrastructure failure,
so the student is not penalized for the platform's error.

### `func (Service) gradeKindModes`

gradeKindModes runs the given modes for a session in one clean room and
stores the failure text for the hint prompt.

### `func kindTaskMode`

kindTaskMode validates that a script-graded task's mode belongs to its kind.

### `func (Service) verifyKindTask`

verifyKindTask is VerifyTask's path for a lab whose lab_type has a
registered Kind: script-graded tasks run in a clean room; writeup_review
tasks are never run here.

A student closing the tab must not abandon a half-graded Check.

### `func (Service) applyKindResult`

applyKindResult turns a GradeResult into the VerifyResult/score pipeline.

## service_kind.go

### `func kindFor`

─── Lab-kind runtime (backend/internal/labkinds) ────────────────────────────

Everything here is kind-agnostic: the core labs code asks the registry
"is there a Kind for this lab_type?" and, if so, works only through the
labkinds.Kind interface and the generic labkinds.VariantView.

kindFor resolves the pluggable Kind for a lab, if its lab_type has one.

### `func (Service) completionPolicy`

completionPolicy is the lab kind's completion policy; labs with no kind
(every hand-authored type) complete when the last required task passes.

### `func pickVariantKey`

pickVariantKey deterministically maps (user, lab) onto one of keys —
docs/debug-labs.md §B6: stable per student so retries, hints and the
debrief stay consistent, different across classmates. keys must be
non-empty and in a stable order (Repo.ListVariantKeys sorts).

### `func (Service) choosePinnedVariant`

choosePinnedVariant returns the variant_key StartSession pins for a kind
lab, or ErrKindLabNotBuilt if the lab has no build/variants.

### `func WithVariantOverride`

WithVariantOverride makes StartSession pin the given variant instead of the
hash(user, lab) pick. Used only by the instructor preview ("Preview as
student on variant X"); a key that is not one of the build's variants fails
the start with ErrKindLabNotBuilt.

### `const BundleKeyPrefix`

BundleKeyPrefix is the private-store prefix every lab bundle lives under.

### `func (Service) StoreBundle`

StoreBundle uploads data to the private store under its content-addressed
key and returns (key, sha256). Immutable and idempotent: identical bytes
always land on the same key. Callers (the builder, later) must call this
BEFORE committing the DB row that references the key.

### `func (Service) downloadBundle`

downloadBundle fetches key from the private store and verifies its sha256.

### `func (Service) loadVariant`

loadVariant loads a variant row and downloads+verifies both bundles.
withGrader=false skips the grader bundle download (seeding, payloads,
debrief never need hidden tests in memory).

### `func variantViewOf`

variantViewOf projects a stored variant row (no bundle bytes) to the view kinds consume.

### `func (Service) sessionVariant`

sessionVariant loads the variant a kind-lab session is pinned to.

### `func sessionBuildID`

sessionBuildID is the build a session's variant belongs to: the build its
pinned task version was published from (so republishing the lab from a newer
build never re-points an in-flight session), falling back to the lab's
current build for versions cut before that link existed. "" = none.

### `const extractBundleScript`

extractBundleScript untars stdin into the workspace as labuser.

### `const WorkDir`

WorkDir is the directory every container lab's files and scripts live in.

### `func ExtractWorkspace`

ExtractWorkspace unpacks a tar.gz into WorkDir through stdin (never argv).

### `func ShellQuote`

ShellQuote wraps s as one single-quoted shell argument.

### `func (Service) seedKindWorkspace`

seedKindWorkspace streams the pinned variant's pristine workspace bundle
into /home/labuser/work via ExecStdin (never argv — docs/debug-labs.md).

## service_kind_api.go

### `const maxWriteupBytes, writeupPassRatio, MaxStudentDiffBytes, ...`

─── Student-facing lab-kind endpoints: session payload, debrief, write-up
review. All kind-specific content comes through labkinds.Kind. ─────────────

writeupPassRatio is the share of rubric key points a write-up must
cover to earn its task's points.

MaxStudentDiffBytes caps the student's git diff shown to the hint
prompt / debrief (docs/debug-labs.md §6: ≤ 8 KB).

### `func (Service) kindContext`

kindContext loads the session, its lab and Kind (IDOR via GetSession).

### `func (Service) SessionKindPayload`

SessionKindPayload returns the student-safe workspace block for GET
/api/labs/sessions/{id} — (key, payload) where key is the kind name (e.g.
"debug"). ok=false for a lab with no registered kind.

### `func (Service) GetDebrief`

GetDebrief returns the post-completion debrief: the kind's payload (root
cause, reference fix…), the student's own diff vs baseline (captured at
Finish) and the latest persisted write-up review. Only for a completed
session.

### `type WriteupReviewResult`

─── Write-up review (grader='writeup_review') ───────────────────────────────

WriteupReviewResult is the response of POST .../writeup-review. Feedback
names what was covered; it never reveals which key points are missing.

### `type writeupModelOutput`

writeupModelOutput is the structured shape the model must return.

0-based indexes into key_points

### `func writeupCacheKey`

writeupCacheKey: sha256(session + "writeup" + sha256(content)) — docs/
debug-labs.md §6.

### `func parseWriteupOutput`

parseWriteupOutput extracts and validates the model's JSON.

### `func (Service) ReviewWriteup`

ReviewWriteup grades the session's write-up file against the variant's
rubric. AI is called once per distinct content (cache), ≤3 fresh reviews
per session; the student text is delimited as untrusted.

### `func (Service) persistWriteupReview`

persistWriteupReview stores the latest review for the debrief. A repeat
review of an already-passed write-up earns 0 new points, so the points the
first pass earned are carried over rather than overwritten with 0.
Best-effort: the review itself already succeeded.

## service_ports.go

### `const portsRateLimitSeconds`

portsRateLimitSeconds is the per-session cooldown between port scans —
tighter than the 5s client poll interval so a caller hitting this directly
(bypassing the poll) can't drive repeated container exec calls.

### `const ttydContainerPort`

ttydContainerPort is the in-container port ttyd always listens on; it is
infrastructure, never a student app, so port listings exclude it.

### `type LabPort`

LabPort is one listening TCP port detected inside the session container.
ProcessName is best-effort: empty when the port->pid->comm resolution
below couldn't identify (or wasn't permitted to read) the owning process.

### `type LabPortsData`

LabPortsData is the response shape for ListPorts.

### `const portScanScript`

portScanScript prints every listening TCP port inside the container, one
"port\tprocess_name" pair per line (process_name empty when unresolved),
by parsing /proc/net/tcp{,6} (state 0A = LISTEN) for the port->inode
mapping and then walking /proc/[pid]/fd/* to match each inode's
"socket:[N]" symlink target back to the owning pid, whose name comes from
/proc/[pid]/comm. Uses only bash builtins + coreutils — lab images ship no
ss/lsof/fuser. The fd walk is best-effort: a pid whose fd directory this
script can't read (owned by a different container user) simply yields no
name for that port rather than failing the whole scan.
Only wildcard binds (0.0.0.0 / ::) are listed: labproxy dials the
container's network IP, so loopback-bound listeners (e.g. Docker's
embedded DNS on 127.0.0.11) are unreachable through the preview anyway
and only confuse the port list.

### `func parseListeningPorts`

parseListeningPorts converts portScanScript stdout (newline-delimited
"port\tprocess_name" pairs) into a deduplicated, sorted port list with the
ttyd infrastructure port removed.

### `func (Service) ListPorts`

ListPorts returns the TCP ports currently listening inside the session's
container, for the sandbox workspace's port list / preview picker.

Rate limit before touching the container. Fail open on Redis errors
(same policy as RunScript/SubmitAll/VerifyTask).

## service_provision_failure_test.go

### `func TestProvisionFailure`

A full node is reported to the student as a capacity message and must not count as a broken lab.

## service_sandbox.go

### `const runRateLimitSeconds, submitRateLimitSeconds, runScriptTimeoutSec, ...`

─── Sandbox Run / Submit (HackerEarth-style) ────────────────────────────────

Sandbox labs replace the per-task "Check" button with two workspace-level
actions: Run executes the instructor-authored, student-visible run_script
(sample tests — unlimited, never scored) and Submit runs every task's
hidden verification_script in one batch through the same scoring and
completion pipeline single-task verify uses.

maxSubmitAllDuration hard-bounds one SubmitAll request. Each task's own
verifyContainerTask exec is independently capped (10s by default,
TaskSnapshot.VerifyTimeout) by the `timeout` wrapper inside ContainerRuntime.Exec, but that guards each
docker/kubectl exec call, not the request as a whole — without an
aggregate deadline a lab with many tasks (or a daemon-level hang that
exec's own in-container `timeout` can't reach) ties up the request
goroutine for an unbounded time.

### `type RunScriptResult`

RunScriptResult is the response body for POST /sessions/:id/run.

### `type SubmitTaskResult`

SubmitTaskResult is one task's outcome inside a SubmitResult. Stdout and
Stderr carry the failure output as hint context, mirroring the single-task
verify response (verification scripts echo their hints to stdout). Empty
on pass.

### `type SubmitResult`

SubmitResult is the response body for POST /sessions/:id/submit.

### `func (Service) RunScript`

RunScript executes the lab's run_script inside the session container and
returns its raw output. No attempts tracking, no scoring, no DB writes —
sample tests are feedback, not grading.

Rate limit before touching the container. Fail open on Redis errors
(same policy as VerifyTask / RunSnippet).

Run/Submit are sandbox-workspace-only actions (docs/labs.md: "playground
labs also render the IDE shell, just with no Run/Submit"; terminal/
guided use the per-task Check flow instead). Checking lab_type
explicitly here — rather than relying on ErrNoRunScript's nil check
alone — means a terminal/guided lab can never expose this endpoint even
if a run_script were somehow set on it, and gives a correct 409 instead
of piggybacking on "no run script configured".

### `func (Service) SubmitAll`

SubmitAll runs every task's hidden verification script in snapshot order
through the same attempt/score/completion pipeline as single-task verify.
Already-passed tasks are reported passed without re-running (verification
is idempotent per task, matching finalizeTaskPass's ErrTaskAlreadyPassed
handling). Session completion — including course-module unlock — happens
inside finalizeTaskPass exactly as it does for per-task Check.

Run/Submit are sandbox-workspace-only actions — see RunScript's doc
comment. This used to only exclude LabTypeCode, which meant a
terminal/guided lab could reach this endpoint and batch-run every
task's verification script through a single 10s rate limit, bypassing
the per-task 3s VerifyRateLimitSeconds those lab types are meant to
use.

Bounds the whole batch, not just each task's own exec — see
maxSubmitAllDuration's doc comment.
A client disconnect must not abandon a half-graded Check (grading and
score persistence run to completion); the deadline still bounds it.

Lab kinds: one clean-room sandbox grades every pending script task in
this Check (one start, one cooldown), instead of one sandbox per task.

writeup_review tasks are completed only via the writeup-review
endpoint, never by a Check.

finalizeTaskPass computes the completion-time score from the
in-memory session.Score — keep it current across the batch so a
later task completing the session doesn't clobber earlier points.

## student_response_test.go

### `var forbiddenResponseKeys`

forbiddenResponseKeys are fields no learner-facing lab response may carry:
graders, solutions, hint/explanation prompts, scripts and the image name.

### `func TestStudentLabResponsesNeverLeakGraderFields`

Every learner-facing lab payload is built from an explicit allowlist: no
secret key, and none of the secret values, survives serialisation.

## warmpool.go

### `const warmPoolActiveWindow, warmPoolStartsWindow, warmPoolScheduleHorizon, ...`

─── Warm pool planner ───────────────────────────────────────────────────────

Demand-driven sizing of the pre-warmed sandbox pool, one pool per IMAGE.
Every tick (cron, 1 min) the planner:

 1. retires stale rows (image left the catalog, ended sessions, stuck warming)
 2. gathers live demand signals in a handful of aggregate queries
 3. computes a per-image target from Little's Law against the image's own
    MEASURED warm-start latency
 4. applies the global container cap
 5. records every decision — target, previous target, the exact input
    snapshot, and a human-readable reason — in lab_warm_pool_decisions,
    so /admin/labs/warm-pools can show what was decided, based on what,
    at what time
 6. converges reality: starts missing containers (bounded per tick),
    trims excess ready ones

Scale-up is deliberately slower than scale-down: an idle warm container
costs RAM every minute, while a cold start costs one student one warmup
window, once.

warmPoolActiveWindow defines "someone is on the platform right now".

warmPoolStartsWindow is the recent-demand lookback, and the denominator
of the measured arrival rate.

warmPoolScheduleHorizon is how far ahead batch/module schedules count.

warmPoolStuckAfter retires warming rows that never became ready.

warmPoolHeartbeat forces a decision row even when the target is
unchanged, so the admin page always shows a recent "why" for any image
with active or wanted pool state. An image that is stably idle (target 0,
previous target 0 — nothing warm, nothing wanted) skips even this
heartbeat: see recordDecision's idle-skip.

warmPoolDecisionRetention bounds the audit log.

### `func startBudget`

startBudget bounds how many warm containers a single reconciler run may
provision, so a fleet-wide deficit ramps up gradually instead of
saturating the host in one tick. Proportional to the global cap rather
than a flat constant: a small deployment (globalMax=20) still gets the
same 3/tick as before, but a large one (globalMax=500) gets ~50/tick
instead of the same 3 — convergence time no longer scales linearly with
catalog size. Floor of 3 keeps a tiny/unset deployment from being left
with 0 budget.

### `type WarmPoolOverride`

WarmPoolOverride is an operator's manual override for one image's pool,
parsed from LABS_WARM_POOL_OVERRIDES. Absent = mode "auto" with the default
ceiling, which is the intended steady state — the overrides exist for
incidents ("stop warming this image now") and for load tests, not for
routine tuning, because the auto policy sizes from measured demand and
measured warmup and has nothing a human would hand-tune better.

Mode is WarmPoolModeAuto, WarmPoolModeFixed, or WarmPoolModeOff.

Size is the pinned pool size when Mode is "fixed"; it is also the
ceiling for "auto" when non-zero, replacing WarmPoolDefaultMaxSize.

### `type WarmPoolPlanner`

WarmPoolPlanner owns the reconcile tick. Constructed once in main.go and
shared by the cron job handler.

### `func NewWarmPoolPlanner`

NewWarmPoolPlanner returns a planner. globalMax caps total warm containers
across all images (LABS_WARM_POOL_GLOBAL_MAX); overrides is the parsed
LABS_WARM_POOL_OVERRIDES map (may be nil).

### `type warmPoolInputs`

warmPoolInputs is the exact signal snapshot a decision was computed from;
persisted as lab_warm_pool_decisions.inputs.

### `func (WarmPoolPlanner) Tick`

Tick runs one reconcile pass. Errors on individual images are logged and
skipped so one bad image cannot stall the whole pool.

Any image whose ImageProfile.SkipPreWarm is true is never pre-warmed —
e.g. today's nested-Docker (Docker-in-Docker) labs: an idle elevated
container sitting unclaimed is pure risk with no student waiting on it.
These sessions always cold-start via Service.StartSession instead.

### `func warmupEstimate`

warmupEstimate is W for Little's Law plus where it came from. Order: the
image's measured warm-start EWMA (`measured`); else the average cold start
(`running_at - started_at`) of real sessions on the image over the last
14 days (`cold_start`); else WarmPoolDefaultWarmupSeconds (`default`).
The cold-start step closes a chicken-and-egg gap: an image whose pool was
never warmed has no warm samples, and the 20s default under-states real
starts (QA #794 saw p95 91s), which kept every target at zero. The admin
warm-pool table shows the same value and source instead of the raw `0s`
EWMA column.

### `func computeWarmTarget`

computeWarmTarget is the sizing policy: Little's Law against the image's own
measured warm-start latency.

	N = λ × W × safety
	λ = arrivals per second (measured, or predicted from the same hour last month)
	W = seconds this image takes to become ready (measured)

λ×W is the expected number of students who will ask for this image during one
warmup window — precisely the number of containers that need to already exist
for nobody to wait. The safety factor covers arrival burstiness (real traffic
is not Poisson-smooth; a class of students clicks together).

The predecessor policy was `ceil(starts_60m / 2)` with no W term at all,
which sized a 2-second image and a 30-second image identically. That is
backwards twice over: it over-warmed cheap images (holding RAM to save
nobody anything) and under-warmed expensive ones (the only case where a warm
pool pays for itself). WarmPoolMinExpectedArrivals is the other half of that
fix — below it, warming is not worth the RAM, and the pool correctly holds
nothing at all for a fast image with light traffic.

Every branch states its reasoning — this string is what admins see, verbatim.

mode=auto

Arrival rate per second. History is a prediction of the hour ahead, so it
competes with (rather than adds to) the measured trailing hour.

A scheduled cohort is a known, dated spike rather than a rate — it sets a
floor directly, without going through the arrival-rate model.

Report the real cohort size, not the clamped one — an operator
reading "40 students due, pool 5" knows to raise the ceiling.

History alone (nobody enrolled-active, nothing scheduled, no recent
starts) warms at most one sandbox — a cheap hedge, not a fleet.

### `type warmPoolCapHeap`

warmPoolCapHeap is a max-heap (by current target) of indices into a shared
plans slice — lets applyGlobalCap always trim the single largest pool
without rescanning the whole list on every decrement.

### `func (warmPoolCapHeap) Less`

max-heap: largest target first

### `func applyGlobalCap`

applyGlobalCap trims targets so their sum never exceeds the global
container budget. Largest pools shrink first (they hurt least per unit),
and every trimmed plan's reason records the cap. Uses a max-heap so each
of the (sum - globalMax) single-container trims is an O(log images) pop +
push instead of an O(images) rescan of the whole plan list.

### `func skipDecisionWrite`

skipDecisionWrite reports whether recordDecision should skip writing an
audit row: either the target is unchanged and still within the heartbeat
window, or the image is in a stable idle state (target 0, previous target
0 — nothing warm, nothing wanted, nothing changed) regardless of how long
it has been since the last row.

### `func scaleUpOrder`

scaleUpOrder returns the indices of plans that still need scale-up (have <
target), sorted by demand deficit (target - have) descending — largest
gap first — so converge's shared per-tick budget goes to the images with
the strongest demand signal instead of whichever image happens to come
first in plans' arbitrary DB order.

### `func (WarmPoolPlanner) converge`

converge starts missing containers (bounded per tick) and trims excess.
Scale-down runs first for every image unconditionally (no budget contention,
order doesn't matter); scale-up then spends the shared per-tick budget on
images in descending order of demand deficit (target - have).

Atomic delete-if-still-ready: a container listed here a moment
ago may have been claimed by a student's StartSession in the
meantime. deleted=false means exactly that happened — the
container now belongs to a live session and must not be
killed (see DeleteReadyWarmContainer's own doc comment).

### `func (WarmPoolPlanner) startWarmContainer`

startWarmContainer provisions one pool sandbox end to end: start it, wait for
the image's own readiness probe, record how long that took, and publish the
row as claimable. On any failure the row is removed so the next tick retries
from a clean state.

It runs on context.Background() with its own ProvisionTimeoutSeconds budget
rather than the tick's ctx: a container slow to boot can legitimately take
the same budget an ordinary cold-started session gets, while the reconciler
job's scheduler-level timeout defends against a different failure mode (the
job hanging) and is set well below it. Inheriting the tick's deadline would
abort every warm start for any image slow enough to need the full cold-start
budget — exactly the images a warm pool exists for.

Measure the whole start-to-ready span, not just the probe wait — that is
what a student cold-starting this image actually pays, and therefore the
W that belongs in Little's Law.

### `func (WarmPoolPlanner) retireStale`

retireStale kills/deletes rows that no longer serve any purpose.

## warmpool_overrides.go

### `func ParseWarmPoolOverrides`

ParseWarmPoolOverrides parses LABS_WARM_POOL_OVERRIDES — a comma-separated
"image=mode[:size]" list — into the planner's override map.

	mindforge/lab-k8s:1.31=fixed:2     pin this image's pool at 2
	mindforge/lab-docker:27=off        never pre-warm this image
	mindforge/lab-python-web:3.12=auto:3   automatic, but ceiling 3 not 5

Entries split on the FIRST "=" rather than the last colon (the trick
LABS_IMAGE_PROFILES needs): an image reference always contains a colon for
its tag and never an "=", so "=" is the only unambiguous separator here.

Returns an error rather than exiting so the caller decides how a bad value
fails; main.go treats it as fatal, because silently ignoring a typo'd
override would leave an operator believing they had disabled warming for an
image that is in fact still being warmed.

"fixed" with no size is almost certainly a typo for "off" — pinning a
pool at zero is what "off" is for, and silently reading it as zero
would look identical to a working override in the admin view.

## warmpool_test.go

### `func TestStartBudget`

─── startBudget ──────────────────────────────────────────────────────────

unset/disabled — floor still applies

small deployment — same as the old flat constant

still below the floor after the ratio

large deployment — ratio, not the old flat 3

### `func autoInputs`

─── computeWarmTarget: Little's Law sizing ───────────────────────────────

autoInputs builds the mode=auto signal snapshot for a lab image seeing
startsPerHour real starts and taking warmupSeconds to become ready.

### `func TestComputeWarmTarget_WarmupCostDecidesAtEqualTraffic`

The property the whole re-architecture turns on: at IDENTICAL traffic, an
image that is expensive to boot gets warmed and a cheap one does not. The
predecessor formula (ceil(starts/2), no warmup term) returned the same
number for both, which over-warmed cheap images and under-warmed the only
kind that pays for a pool.

### `func TestComputeWarmTarget_ScalesWithArrivalRate`

λ=500/3600, W=2s, safety 2 → 0.56 → 1. A cheap image DOES pool once
traffic is high enough; the threshold is about expected arrivals, not a
blanket "fast images never warm" rule.

Same traffic, W=30s → 8.33 → 9, clamped by MaxSize.

### `func TestComputeWarmTarget_ScheduledCohortSetsFloor`

A dated spike bypasses the arrival-rate model entirely: 40 students due
within the hour on an image with zero recent traffic still warms up to
the ceiling.

### `func TestComputeWarmTarget_HistoryAloneHedgesWithOne`

History predicts real demand but no enrolled user is active and nothing
is scheduled — warm exactly one as a cheap hedge, never a fleet.

### `func TestEffectiveWarmupSeconds_FallsBackUntilMeasured`

─── effectiveWarmupSeconds ────────────────────────────────────────────────

### `func TestParseWarmPoolOverrides`

─── ParseWarmPoolOverrides ───────────────────────────────────────────────

Split on "=" not the last colon — the image's own tag is a colon.

### `func TestApplyGlobalCap_NoOpBelowCap`

─── applyGlobalCap (heap-based trim) ─────────────────────────────────────

### `func TestScaleUpOrder_SortsByDeficitDescending`

─── scaleUpOrder ──────────────────────────────────────────────────────────

image A: target 5, have 0 -> deficit 5 (largest gap, should go first)
image B: target 6, have 5 -> deficit 1
image C: target 2, have 2 -> deficit 0, excluded entirely

### `func TestSkipDecisionWrite`

─── skipDecisionWrite ──────────────────────────────────────────────────────

### `type fakeRuntime`

─── Readiness probe ───────────────────────────────────────────────────────

fakeRuntime is a ContainerRuntime whose readiness probe fails for the first
probeFailures calls, and whose liveness is controllable.

### `func TestWaitContainerReady_ShortCircuitsOnDeadSandbox`

The sandbox's entrypoint exited (lab-k8s bails when kube-apiserver never
came up). Without the liveness check this would poll until the caller's
entire provisioning budget drained, turning a 5s failure into a 3m one.

## provision_resume.go

### `func (Service) ResumeProvisioning`

A server that dies during setup leaves a session in provisioning. The setup holds a 30 second Redis lease, so a missing lease means nobody is working on it. A second key counts tries; after two the session fails, so a broken image cannot loop.

## share.go

### `const watchableBy`

The one definition of "may ask to watch this learner", used by the list, the request, the token, the replay and the sweep. $1 is the org, $2 the mentor, alias `s` the session. `groups.manage` is deliberately not a bypass.

### `func (ShareService) MintToken`

Permission and relationship are checked again here, not only when the request was made, so a mentor removed from a group cannot reconnect. The audit row is written before the token exists: an attach that is not audited cannot happen.

### `func (ShareService) Decide`

Scoped by the learner's id only, not by org, so a learner who switched org can still end a session that is being watched.

## recording.go

### `func (ShareService) SetRecording`

The Redis marker is set after the row commits. If Redis fails, the row exists with nothing recorded and the learner sees the error.

ponytail: the buffer stays in Redis until the session ends, up to 5 MB for each opted-in session, and Redis runs with `noeviction`. That is fine at the default limit of concurrent sessions; write parts to object storage during the session if that limit grows a lot.

## share_sweep.go

### `func (ShareService) Sweep`

A recording is stored a few seconds after its session ended, so the proxy's last buffered output is in it. Deletion is always "delete the row"; the trigger queues the object. Tombstones are dropped only after the object and the Redis keys are gone.
