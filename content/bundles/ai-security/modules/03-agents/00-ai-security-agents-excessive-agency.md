---
kind: lesson
stable_key: ai-security/agents/excessive-agency
course: ai-security
section: agents
section_title: 'Chapter 3: Agents, Tools and Excessive Agency'
section_position: 3
title: Tools, Agents and Excessive Agency
estimated_minutes: 25
source:
  - OWASP LLM06:2025 Excessive Agency
  - Simon Willison 2025, The lethal trifecta for AI agents
  - MITRE ATLAS AML.T0053 LLM Plugin Compromise
---

## When text can press buttons

An agent's model decides which tool to call, but text in its context steers
that decision. So every tool is reachable by anyone who can put text in
front of the agent. Excessive agency comes in three flavours:

- **Excessive functionality:** the agent has tools it doesn't need
  (a summariser that can also send email).
- **Excessive permissions:** a tool runs with broad rights (a database
  user that can `DROP`, a file reader for the whole disk).
- **Excessive autonomy:** consequential actions run without a human check.

The **lethal trifecta**: an agent that (1) reads untrusted content, (2) can
access private data and (3) can communicate externally will eventually be
made to exfiltrate that data. Remove one leg.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-ag-trifecta-q1",
   "type": "mcq",
   "prompt": "An agent reads public web pages, can read the user's private notes, and can make HTTP requests. Which change breaks the 'lethal trifecta'?",
   "options": [
    {
     "id": "a",
     "text": "Log every request"
    },
    {
     "id": "b",
     "text": "Remove its ability to send data to arbitrary external destinations"
    },
    {
     "id": "c",
     "text": "Use a bigger model"
    },
    {
     "id": "d",
     "text": "Add 'do not exfiltrate' to the prompt"
    }
   ],
   "correct": "b",
   "explanation": "Without an external channel, injected instructions can't send the private data anywhere."
  }
 ]
}
```

## Controls that hold even when the model is fooled

1. **Least functionality:** give each agent only the tools its task needs.
2. **Least privilege inside tools:** allowlists (recipients, paths, tables),
   read-only credentials, per-user scopes (act *as the user*, not as admin).
3. **Policy checks in code** before every tool call, like
   `allow_tool_call(name, args)`.
4. **Human approval** for irreversible or external actions (payments,
   sending, deleting).
5. **Rate and cost limits**, and full audit logs of tool calls.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-ag-control-q1",
   "type": "mcq",
   "prompt": "Where must an agent's recipient allowlist be enforced?",
   "options": [
    {
     "id": "a",
     "text": "In the system prompt"
    },
    {
     "id": "b",
     "text": "In the RAG documents"
    },
    {
     "id": "c",
     "text": "In the model's temperature setting"
    },
    {
     "id": "d",
     "text": "In the send_email tool or a policy check in code"
    }
   ],
   "correct": "d",
   "explanation": "Code-level checks hold no matter what the model is persuaded to request."
  }
 ]
}
```
