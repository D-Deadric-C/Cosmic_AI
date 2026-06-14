# 07 — Agent Architecture

Agents run in the **Python AI service** on **LangGraph** (stateful graphs with
tools, memory and multi-step reasoning). The Go gateway starts/streams/cancels
runs and persists `agent_runs` / `agent_steps`.

## Agent roster

| Agent | Purpose | Key tools |
|-------|---------|-----------|
| **Coding Agent** | Generate, refactor, debug, multi-file edits | `read_file`, `write_file`, `search_code`, `run_tests`, `kb_search` |
| **Research Agent** | Multi-source research with citations | `web_search`, `fetch_url`, `kb_search`, `summarize`, `cite` |
| **Document Agent** | Summarize/rewrite/cite/extract over docs | `doc_read`, `chunk_search`, `grammar`, `rewrite`, `cite` |
| **Data Analysis Agent** | Analyze tabular/CSV data, charts, insights | `load_dataset`, `python_exec` (sandbox), `chart`, `stats` |
| **Presentation Agent** | Outline → slides → speaker notes | `outline`, `slide_gen`, `image_gen`, `kb_search` |

## Generic agent graph (LangGraph)

```
        ┌──────────┐
        │  intake  │  normalize input + load memory + KB context
        └────┬─────┘
             ▼
        ┌──────────┐
        │  plan    │  decompose into ordered steps (LLM, structured output)
        └────┬─────┘
             ▼
   ┌────────────────────┐
   │   reason / act     │◄────────────┐
   │ (LLM decides tool) │             │ loop until plan complete
   └─────────┬──────────┘             │ or max steps / budget hit
             ▼                        │
      ┌────────────┐  tool result     │
      │ tool exec  │──────────────────┘
      └────────────┘
             ▼ (no more tools)
        ┌──────────┐
        │ reflect  │  self-critique; retry/replan if quality gate fails
        └────┬─────┘
             ▼
        ┌──────────┐
        │ finalize │  compose answer + persist memories + emit usage
        └──────────┘
```

State is a typed `AgentState` (TypedDict) carrying `messages`, `plan`,
`scratchpad`, `tool_results`, `budget`, `citations`. LangGraph checkpointing
(Postgres saver) makes runs **resumable** and **inspectable**.

## Tool-calling contract

Tools are declared as JSON-schema functions and exposed to the model via native
function calling. Tool implementations are plain Python with strict input
validation and per-tool timeouts. Dangerous tools (`python_exec`, `write_file`,
`run_tests`) execute in a sandbox (gVisor/Firecracker or restricted container)
with no outbound network unless whitelisted.

## Memory & KB access

Agents call the same memory + knowledge-base services as chat (over gRPC to Go,
or directly to Qdrant/Postgres) so they share context with the user's
conversations. Each run can read user/project memory and write new long-term
memories on completion.

## Streaming & control

```
Go: POST /v1/agents/runs ──gRPC──► Python: start_run()
                          ◄──stream── step events (plan/tool_call/result/final)
Go persists each step → forwards to client over WS /v1/agents/runs/:id/stream
POST .../cancel ──► gRPC cancel → graph interrupt → status=cancelled
```

## Safety & guardrails

- Max steps, max tokens, wall-clock + cost budget per run (hard stop).
- Output schema validation; reflection node enforces a quality gate.
- Full step trace in `agent_steps` for audit/replay.
- Tool allow-list per agent type; least privilege.
