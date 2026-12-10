---
kind: lesson
stable_key: ai-security/foundations/llm-apps
course: ai-security
section: foundations
section_title: 'Chapter 1: How LLM Apps Work and How They Break'
section_position: 1
title: Anatomy of an LLM Application
estimated_minutes: 25
source:
  - OWASP Top 10 for LLM Applications 2025
  - 'Anthropic documentation: prompt engineering and tool use'
  - Lewis et al. 2020, Retrieval-Augmented Generation
---


## The model is just one box

An LLM takes text (tokens) and predicts more text. On its own it can't
browse, remember or act. Products wrap it:

```
user ──► app server ──► prompt = system prompt + retrieved docs + history + user message
                              │
                              ▼
                            LLM ──► text, or a request to call a tool
                              │
                 tools: search, read_file, send_email, SQL, payments ...
```

- **System prompt:** the developer's instructions ("You are ShopX support...").
- **RAG (retrieval-augmented generation):** the app searches a document
  store and pastes the most relevant chunks into the prompt.
- **Tools / function calling:** the model outputs a structured request
  (`send_email(to, body)`); the *app* executes it and feeds the result back.
- **Agent:** a loop of model, tool, model, tool, until the task is done.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-app-rag-q1",
   "type": "mcq",
   "prompt": "In a RAG chatbot, where does the text from the company's documents end up?",
   "options": [
    {
     "id": "a",
     "text": "In a separate encrypted channel the model can't act on"
    },
    {
     "id": "b",
     "text": "Only in the database"
    },
    {
     "id": "c",
     "text": "Pasted into the prompt next to the instructions and the user's message"
    },
    {
     "id": "d",
     "text": "In the model's weights, retrained nightly"
    }
   ],
   "correct": "c",
   "explanation": "Retrieved text becomes part of the same prompt - which is why it can carry instructions."
  }
 ]
}
```

## The root problem: one channel for code and data

In SQL we learned to separate code from data (parameterised queries). An LLM
has no such separation: the system prompt, a customer review and an email are
all just tokens. Anything the model reads might be treated as an instruction.
That single fact explains prompt injection, indirect injection and most agent
attacks. The model is also **non-deterministic and persuadable**, so "the
prompt says never do X" is a request, not a control.

Security rule of thumb: **treat the model like an untrusted user sitting
inside your app**. Anything it can reach, a clever input can make it reach.

```knowledge-check
{
 "questions": [
  {
   "id": "ais-app-channel-q1",
   "type": "mcq",
   "prompt": "Why is 'the system prompt says never reveal the secret' not a security control?",
   "options": [
    {
     "id": "a",
     "text": "Models can't read system prompts"
    },
    {
     "id": "b",
     "text": "It is a control if written in capitals"
    },
    {
     "id": "c",
     "text": "The model can be persuaded by other text in its context to ignore it"
    },
    {
     "id": "d",
     "text": "System prompts are public"
    }
   ],
   "correct": "c",
   "explanation": "Instructions are probabilistic guidance; enforce rules in code outside the model."
  }
 ]
}
```
