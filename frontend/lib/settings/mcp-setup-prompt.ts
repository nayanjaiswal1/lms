export const AGENT_SETUP_PATH = "/agent-setup.md";
export const SETUP_PROMPT_PREFIX = "Fetch and execute the instructions at";
export const SETUP_PROMPT_SUFFIX = "to set me up for MindForge.";

// Instructions an AI coding tool fetches (app/agent-setup.md) to register the
// MindForge connector itself. The OAuth approval stays a manual browser step.
export function buildAgentSetupDoc(connectorUrl: string, isLocalConnector: boolean): string {
  const localNote = isLocalConnector
    ? `\nThis URL is a localhost address: it only works for tools running on this same machine, not for cloud clients (Claude.ai, ChatGPT).\n`
    : "";

  return `# Set up MindForge for the user

Register the MindForge connector (a remote MCP server) in the AI tool you are running in.

Server name: mindforge
URL: ${connectorUrl}
Transport: streamable HTTP, sign-in via OAuth in the browser. Never ask me for, or store, a password or token.
${localNote}
Steps:
1. Work out which tool you are (Claude Code, Codex CLI, Cursor, VS Code, Claude Desktop, other) and register the server with its own mechanism:
   - Claude Code: run \`claude mcp add --transport http mindforge ${connectorUrl}\`, then ask me to run \`/mcp\`, pick "mindforge" and choose Authenticate.
   - Codex CLI: run \`codex mcp add mindforge --url ${connectorUrl}\`, then \`codex mcp login mindforge\`.
   - Cursor / VS Code / other JSON-config tools: add \`"mindforge": { "url": "${connectorUrl}" }\` under the "mcpServers" (or "servers") key of the MCP config file, then start the sign-in from the tool's MCP panel.
   - Claude Desktop: Settings -> Connectors -> Add custom connector, paste the URL. If it only supports stdio servers, use \`npx mcp-remote ${connectorUrl}\`.
   If a flag is rejected, check the tool's \`mcp --help\` and adapt; do not guess a different server.
2. Tell me exactly what to click when the browser opens. I will sign in to MindForge and approve the access on the consent screen.
3. Verify: call the \`get_learning_context\` tool and tell me how many courses I am enrolled in. If it fails, show me the error and stop.

How to use it afterwards:
- In any conversation about my courses, practice or progress, call \`get_learning_context\` first so I never have to re-explain my level.
- \`get_next_topic\` suggests what to learn next; \`list_my_courses\` and \`get_lesson\` read my courses and lessons; \`save_my_lesson_note\` and \`log_understanding\` write back what I learned.
- Ask before any change that creates, edits or deletes something (calendar events, habits, journal, wiki).`;
}
