# Side question long conversations and context budget

Revised 2026-09-11. The previous implementation treated the character count of the request JSON as the token count as-is and inherited the main task's 32K output reservation as-is, so when there was a lot of HTML, JS, or tool results it rejected normal side questions up front.

## Comparison with open-source implementations

- [Grok CLI side question context](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/agent.ts#L739): it extracts some fragments from the most recent user and assistant text, with a character budget of about 2000 characters and up to 400 characters per item. This path does not keep a record of consecutive side question exchanges.
- [Grok CLI independent request](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts): it keeps a separate cancel signal. If the model supports it, the output limit is 2048 tokens. It provides no tools.
- [Grok CLI main session compaction](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/compaction.ts): it estimates tokens, keeps recent content, folds new content into the previous summary, and handles truncation across turn boundaries.
- [OpenCode session compaction](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/compaction.ts): it estimates the whole request, reserves output and buffer, adds a rolling summary to recent content, and sends a summary request with no tools. By default this implementation uses a recent budget of 8000 and a summary output limit of 4096 tokens.
- [OpenCode overflow recovery](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/runner/llm.ts): it attempts overflow recovery only when assistant output has not started yet, and a call made after recovery does not re-enter the same overflow recovery path.

ARTEX referenced the approach of an independent output budget, recent content plus a rolling summary, and bounded recovery. It keeps norma v0.3.6's structured messages and tool pairing as they are, but it did not carry over Grok's text extraction approach, and it does not record OpenCode's main session compaction events in the ARTEX main transcript either.

## Request budget and execution

- Messages use norma's approach as-is, estimating UTF-8 bytes per content block and adding a 4/3 margin. On top of that it counts the system prompt, tool schema, and message packaging overhead. This estimate is not the model's exact token count.
- A side question's output is at most 8192 tokens by default, and it does not exceed an output limit already set in the main configuration either. The service environment variable `ARTEX_BTW_MAX_OUTPUT_TOKENS` can set a limit in the 256–32768 range, and it does not change the product default model or the main task parameters.
- The input budget is the context window minus the output limit and a safety margin, and when the window size is unknown it uses the platform default of 200K. The safety margin is 5% of the window, with a minimum of 128 tokens and a maximum of 8192 tokens.
- Successful exchanges are loaded up to 20 bundles at a time in increasing ordinal order. Verbatim text is kept for up to 20 bundles, and its token budget is within 1/4 of the input budget and does not exceed 16K.
- Exchanges that exceed the budget are folded into a rolling summary. The summary carries the source record and the context time point together. Past assistant answers are not the same as new tool evidence, so when they conflict the most recent main snapshot wins.
- If the main context is still too long, it summarizes only the old messages of the copy and keeps recent content up to 8K tokens. The cut point does not split a tool call from its result. If a single bundle is too large, the whole bundle goes into the summary.
- The summary input is split safely on a UTF-8 basis to fit the window size actually remaining, and the output limit is 2048 tokens. An empty summary, a truncated response, a tool call, and an over-budget summary are all not written to the cache. Within one side question the summary is called at most 12 times and shares the same 120-second timeout. When it reaches the limit it ends clearly as a failure instead of repeating without bound.
- If the model returns a context overflow for the first time and no text or tool call has been emitted yet, it reduces further and retries at most once. If the estimated size does not shrink, it stops recovery immediately. Other model errors or partially streamed output do not trigger this recovery.
- All usage already accounted, including summaries, failed attempts, and usage at the time of cancellation, accumulates into the same side question request. If the Provider does not return usage, it records only 0 and does not dress an estimate up as real usage.

## Persistence and UI

`side_question_sessions.memory` stores summaries of old exchanges, the ordinal that has been folded in, and the main context summary cached per snapshot identity. `side_question_requests.context_info` stores the preparation stage, the number of bundles actually re-included, the summary usage detail, and the budget estimate.

A summary is saved only while the original request is still running and the clear version matches. Clear also wipes the cache, and a late-arriving write does not revive data that has already been cleared. A new snapshot does not reuse the previous snapshot's summary. The summary field is saved together with the v3 task archive; when restoring an old v3 that lacks the field it is filled with an empty object, and v1 · v2 remain compatible.

POST accepts and returns the request first, runs preparation and compaction in the background, and holds neither the admission lock nor a database transaction. SSE and the history screen show the preparation, exchange cleanup, copy compaction, and response stages. A compaction failure is stored as the failure terminal state of that side question request. The frontend keeps the error, restores the draft of the question that failed this time, and does not cover the input with a floating notification. History polling also no longer clears a submit error.

## Validation record

- Replay of 19 · 20 · 21 · 50 bundles, preservation of old conclusions beyond 20 bundles, reuse of the summary cache after a restart: automated checks passed.
- Very long Chinese answers and code context, request budget splitting, tool pairing, snapshot immutability, cache invalidation on a new snapshot: automated checks passed.
- Summary failure · cancellation · truncation · over-length · tool return, clear race, call limit, the single overflow recovery and no retry on partial streams: automated checks passed.
- Paging on an independent PostgreSQL, restart, v1 · v2 · v3 archives, archive restore of the summary cache and budget metadata, an old v3 without the new fields, and the case where 20 parent sessions share four concurrent execution slots: passed.
- Go candidate service build, frontend TypeScript check, Biome check of the modified components, and a Next.js production build in an independent directory: passed.
- With the built-in browser and an independent UI fixture, at 1280×720 and 390×844 resolutions, verified the exchange cleanup stage, the summary scope notice, draft recovery after a failure, absence of floating error notifications, absence of horizontal overflow, and absence of console errors. The temporary fixture was removed.
- Read-only replay of a Worker snapshot already present locally passed the new budget check. For example, Worker #3's 293085-character snapshot is no longer wrongly rejected by a local character count. This item involved no external model call.
- The real conversation test that was going to send a private Worker snapshot to Grok this time was rejected by automatic approval review and did not run, so it is not counted as a passing item.
- The local backend was restarted at 2026-09-11 00:37 at the user's request, using the original database, data directory, and login configuration as they were. The SHA-256 of the executable and of the candidate binary matched, and `/api/health` returned healthy for both the backend and the frontend proxy.

Validation commands (using only an independent test DB):

```sh
go test -race ./sidequestion ./db ./server -run 'TestSide|TestCheckpoint|TestSnapshot|TestBuildRequest|TestService|TestMainSide|TestTaskArchive' -count=1
go build ./cmd/artex
npx tsc --noEmit
npm run build -- --webpack
```

The frontend production build used an independent copy so as not to overwrite the `.next` of the current preview. The candidate service is in `/private/tmp/artex-btw-budget-candidate`, and it was copied to `/private/tmp/artex-btw-preview/artex` and run there. The original binary was backed up as `artex.before-context-budget` in the same directory.
