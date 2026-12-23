# ARTEX `/btw` side questions

Regular chat, the MainAgent of a task, and the Worker that the current task launched directly each support side questions separate from the main conversation. Typing `/btw question` in the main input submits a side question, and typing `/btw` with no content or pressing the "side question" button opens the history of previous side questions. On desktop it is shown as a resizable sidebar, and on mobile as a Drawer.

A side question response is generated from the agent context snapshot at the moment the question was submitted, and it supports streaming display, follow-up questions, stop, and clear. Closing the panel, refreshing the page, or dropping the SSE connection does not cancel the model request. Stop affects only the one side question currently in progress; clear cancels the side questions and also deletes the side question history, but leaves the main context snapshot as it is.

## Implementation scope

It uses Go, norma v0.3.7, Next.js, and the existing Markdown · ResizablePanel · Drawer · AlertDialog components as they are, and it neither modifies the norma source nor adds new dependencies for side questions. Planner, a Worker inherited from another task, and promotion of tool-type subtasks are outside the scope of this round.

```mermaid
flowchart LR
    A[Main agent QueryDeps] --> B[Real Provider binding]
    B --> C[Immutable structured snapshot]
    B --> D[Main agent's normal tool loop]
    C --> E[(Latest snapshot in PostgreSQL)]
    E --> F[Snapshot + recent successful side-question turns + question]
    F --> G[SideQuestionService single Provider request]
    G --> H[(Separate side-question history and usage)]
    H --> I[Cumulative response SSE / side-question panel]
```

- `capture.go` marks it as a main-loop request only in `Options.Deps.CallModel` · `CallModelSync`. The Provider decorator sits inside the individual model, that is, at the stage after the model is chosen outside the routing pool, so it records the model that was actually selected. Compaction requests and summary requests do not overwrite the snapshot.
- It publishes the snapshot at the moment a request starts, at the moment the model completes its response, and at the moment the run reaches a terminal state. A half-finished response during generation is not published. Tool calls keep their pairing through norma's `MessagesForAPI`, and tool results enter the snapshot at the next main model request or at the run's terminal state. If streaming is interrupted, the last valid boundary is kept.
- The snapshot preserves structured messages, the system prompt, tool definitions, and generation parameters through a JSON deep copy. Model inference does not hold the snapshot lock or a database transaction.
- `SideQuestionService` calls an individual Provider. If needed it first builds a side question summary, and the final response is reduced and retried only once, and only when the context exceeds the limit for the first time and no text or tool call has been emitted yet. It does not create a new agent session, does not connect to the tool executor, main transcript, activity stream, or task graph, and does not go through the task model switching chain. The response keeps tool definitions for compatibility with the existing structured tool context, and summary requests are given no tools. Newly returned tool calls have no execution path.
- There is one running request per parent session, at most four per service process, and the timeout for one request is 120 seconds. A side question uses an independent cancel context under the service lifecycle.
- A side question request stores a reference to the model configuration and a summary of non-sensitive identifying information, and fetches credentials from the existing configuration at request time. If the configuration is deleted or an identifying field such as model, protocol, or address changes, it first requires running the main agent to refresh the snapshot. Tests do not change the product default model.

## Persistence and recovery

`db/schema.sql` creates the `side_question_sessions` and `side_question_requests` tables automatically. The first table stores the parent resource, latest snapshot, run number, version, and clear version, and the second stores the question, accumulated response, status, model, snapshot time, usage, event ordinal, and page ordinal.

The parent session key uses the conversation ID, or a combination of the task ID, exploration ID, and intent ID. Worker does not use a reusable run slot name.

Snapshots are merged and recorded per parent session and flushed once every 250 milliseconds, and the database compares `(run_id, version)` so an older version cannot overwrite a newer one. Immediately before submitting a side question, the selected snapshot is saved once more. On a successful save the large in-memory snapshot is released; on failure the version that has not been recorded yet is kept. Accumulated response content is written at most once every 250 milliseconds as streaming events arrive, and on a terminal state it is saved immediately, retrying a limited number of times on a database error.

When the service starts it marks requests left in `running` from before as `interrupted`, leaves the partial response and usage already stored in the database as they are, and does not automatically run the request again. The most recently saved successful context is usable for the next question right away. If an old session has no snapshot, it requires running the main agent first and does not reconstruct context from the UI activity log.

Clear raises the clear version by one and deletes requests, and a conditional update stops a late-arriving callback from writing again. Physically deleting a parent resource is left to the foreign key cascade; logically deleting a Worker deletes the side question data inside the same transaction and then rejects snapshots that arrive afterwards. Archiving a task first blocks new requests, waits for the main flow to stop, cancels the side questions, and then waits for them to be persisted. The archive format is v3, and it stays compatible with v1 · v2, which have no side question tables.

Records are stored without loss, and a page returns at most 20 entries based on the ordinal cursor. A model request re-includes the most recent successful question and answer verbatim, up to 20 bundles, with that amount limited to fit the token budget; older exchanges are managed as a separate rolling summary. If the main context exceeds the budget, only the old part of the side question copy is summarized, and the recent structured tool calls and their results are kept. Summaries, preparation progress, and usage all fall inside the side question's concurrency, cancellation, and 120-second timeout rules. For details see [Context budget and open-source references (CONTEXT_BUDGET.md)](CONTEXT_BUDGET.md).

## HTTP contract

The following paths are written as `{parent}`, and they follow the existing authentication and resource validation.

- `/api/conversations/{id}`
- `/api/tasks/{id}/chat`
- `/api/tasks/{id}/intents/{iid}`

Per-request returns and behavior are as follows.

- `GET {parent}/side-questions?before={ordinal}` returns `items` sorted newest first, together with the running state (`current`), snapshot metadata (`snapshot`), and next cursor (`next_cursor`). A cursor of 0 means this is the newest page or there is no next page.
- `POST {parent}/side-questions` accepts JSON of the form `{ "question": "…", "client_request_id": "UUID" }`. For a new request it returns 202 with the request object; if the ID and question are the same it returns the existing object with 200.
- `DELETE {parent}/side-questions` cancels and clears the side question exchanges of the current parent session.
- `GET /api/side-questions/{requestID}/events` sends `snapshot` SSE events, where `id` is an increasing ordinal and `data` is the full accumulated request object. When a clear happens it sends `cleared`.
- `POST /api/side-questions/{requestID}/cancel` explicitly cancels the request, and the terminal state can be read from the history or from SSE.

A question is at most 4000 characters. It returns 409 if there is no snapshot, the model configuration changed, the same parent session is busy, or the idempotency ID collides, and 429 when the overall concurrency cap is hit. The SSE connection always sends the accumulated state first on every connection, so the client does not depend on text fragments received earlier. The frontend merges responses by request ID and ordinal, and discards previous callbacks when switching or clearing the parent session.

## Validation and references

Automated checks, real model use, and known limitations are collected in [VALIDATION.md](VALIDATION.md).

For the independent request approach it referenced [Grok CLI's side-question.ts (pinned commit)](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts), and for run isolation [OpenCode (pinned commit)](https://github.com/anomalyco/opencode/tree/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b). ARTEX uses norma's structured messages for context, and it did not use the approach of concatenating text from frontend logs.
