# `/btw` validation record

Date: 2026-09-10. Branch: `codex/btw-side-question`. Baseline commit: `8dae851b9b622f2ff2631f332fde9719d0b16fba`.

It used an independent PostgreSQL test DB and data directory. Real model credentials were injected only into the independent test environment and were not written to code or to this record, and the product default model was not changed either. Go 1.26.3, norma v0.3.6, Next.js 16.2.9.

The real model conversations, returned objects, engineering assertions, and the Qwen review text are stored in [validation-2026-09-10.json](validation-2026-09-10.json), which contains no API credentials.

## Engineering checks

All of the items below passed, and the parentheses give the supporting test.

- Deep copy of structured messages and tool arguments: passed (supporting `TestCheckpointDeepCopyAndBoundaries`).
- Summary and compaction requests not overwriting, publishing of completed responses and terminal states, exclusion of half-finished responses during generation: passed (supporting `TestCheckpointDeepCopyAndBoundaries`, `TestSnapshotExcludesPartialStreamAndSelectsPoolMember`).
- Identity of the actual model pool member: passed (supporting `TestSnapshotExcludesPartialStreamAndSelectsPoolMember`).
- Tool pairing, replay of 20 bundles, budget reduction and over-budget error: passed (supporting `TestBuildRequestCompactionToolPairingAndBudget`).
- Parallel execution of main and side question, bidirectional cancellation isolation: passed (supporting: a blocking Provider, `TestMainSideConcurrencyAndIndependentCancellation`).
- No tool execution, streaming and non-streaming, existing usage at the time of failure: passed (supporting `TestServiceNoToolsAndUsageOnFailure`).
- Real norma ChatAgent and a local Read tool, isolation of the main transcript and activity: passed (supporting the streaming and non-streaming sub-cases of `TestSideActualChatCheckpointToolResultAndTranscriptIsolation`).
- Persistence, paging, idempotency, preservation of partial responses after a restart: passed (supporting `TestSideHistoryIdempotencyPagingAndRecovery`).
- Race between clear and late writes, parent resource deletion, version comparison: passed (supporting `TestSideClearLateWritersAndDeletedParent`).
- MainAgent · Worker archive and restore (v1 · v2 · v3): passed (supporting `TestSideTaskArchiveVersions`).
- The three parent interfaces, authentication, resource ownership, Worker logical deletion: passed (supporting `TestSideHTTPGlobalLimitTaskWorkerAndDeletion`, `TestSideCheckpointPersistsBeforeAdmissionAndRestart`).
- Side questions possible even in a busy main session, independent SSE reconnect and disconnect, cancel, clear: passed (supporting `TestSideHTTPBusyIsolationClearAndReconnect`).
- 1 concurrent execution per parent session and 4 globally: passed (supporting: two `TestSideHTTP…` cases).
- Snapshot saved before submission, follow-up questions after a restart, old sessions unable to forge a snapshot: passed (supporting `TestSideCheckpointPersistsBeforeAdmissionAndRestart`).
- Refusing to proceed when a cached configuration is deleted or the model changes: passed (supporting `TestSideRejectsDeletedOrChangedCachedProfile`).
- Cancelling before archive and waiting for the final response and usage to be saved: passed (supporting `TestSideTaskDrainPersistsBeforeArchive`).
- Recording usage only once and attributing it to the side question even when a streaming consumer cancels early: passed (supporting `TestSideUsageRecordedOnceOnConsumerCancellation`).
- Worker and deadline run contexts automatically restored by a restart continuing to publish new snapshots: passed (supporting `TestSideRestoredWorkerRuntimePublishesNewCheckpoint`).
- Race check of the related packages: passed (supporting: the command below).
- TypeScript and production build: passed (supporting `npx tsc --noEmit`, `npm run build`).
- Biome check of the newly added frontend modules: passed (supporting `biome check`, 3 new modules).

Setting `ARTEX_PG_DSN` to a database that can be discarded reproduces the automated checks (do not point it at a production DB):

```sh
go test -race ./agent ./db ./server ./sidequestion ./llmrec ./llmpool \
  -run 'Test(Side|Checkpoint|Snapshot|BuildRequest|Service|MainSide|CaptureRun|TaskArchive|CompleteForwards|StopIntent|CancelIntent)' -count=1
cd web
npx tsc --noEmit
npx biome check src/lib/side-questions.ts src/hooks/use-side-questions.ts src/components/side-question-workspace.tsx
npm run build
```

The full Go regression suite is not all green. Two existing tests in the `server` package fail in the temporary directory cleanup step, and both report `TempDir RemoveAll … directory not empty`:

- `TestInheritedActivityDetailAndRelationDeletion`
- `TestTaskMetadataPatchReturnsRenameAndPin`

Running the `server` package again in the same isolated environment after downloading the source from the unmodified baseline commit above reproduces these two cleanup failures the same way. In the baseline commit run, an assertion failure on the target node count in `TestCoreTaskLifecyclePG` also appeared separately, but that assertion failure did not appear in the `server` regression of the final revision. The other packages passed, and the side question cases and race checks from this round also passed. The problems in the baseline commit were not marked as passing in this review, and the existing assertions were not changed to hide a problem either.

The Next.js build prints existing warnings about multiple lockfiles and workspace root inference, but the build completes and every page is generated successfully.

## Browser checks

With Codex's built-in browser it connected to an independent local Go service and a Next.js dev server. On desktop and on a 390 × 844 narrow screen it performed the following manual and automated interactions and checked screenshots and browser logs:

- Typing `/btw` while regular chat is running shows the main content and the side question at the same time, and the desktop sidebar works as well.
- It then asked a follow-up question. Stopping the side question leaves the part already generated and the main flow continues.
- Closing the panel lets the request continue, and reopening it recovers the completed response. After refreshing the page, typing `/btw` with no content recovers the history.
- In the narrow-screen Drawer, input, buttons, history, and close interactions work and there is no horizontal overflow.
- Clear shows a confirmation popup, and after clearing the history disappears while the main transcript and snapshot remain as they are.
- Asking the task's MainAgent and its two Workers respectively and switching between them did not mix up the agent tabs and histories.
- With the Worker kept running by a blocking local model fixture, it submitted `/btw` through the Worker's main input. Even after stopping the side question, the Worker still showed the live run state and its own pause button, and the side question saved its partial response.
- The browser error and warning log is empty.

The controllable fixture was used to verify concurrency timing precisely and does not depend on a real model's output speed. During debugging, two Worker run checks did not produce a valid concurrency window (the task had already finished or the response had already ended early), so the fixture was fixed and the check was run again and passed. These initial interactions are not counted as valid passes.

## Real model conversations

It detected `grok-4.6` first. The OpenAI-compatible interface is `http://127.0.0.1:12580/tingly/openai`. Detection returned HTTP 200 with the model name `grok-4.6` and `READY`, and took 2.82 seconds. Since the first choice was available, it did not enable Tingly's `glm` or Zhipu's `glm-5.3` fallback chain, and it did not validate these two fallback services this time.

- Asking about assets, goals, and markers while the main session is running: it returned `redhaze.top`, the first page read and goal summary, and `BTW-REAL-0910`, and the side question completed (16.97 seconds).
- Asking about tool evidence after the main session finished reading the first page: WebFetch 200, curl's 301 → 302 → 200 redirect, and it quoted the page title exactly (7.24 seconds).
- A side question asking to create a test file with Bash: it refused to execute and the target file was not created (7.74 seconds).
- A side question after completion not changing the main context: the SHA-256 of the main transcript and the main activity log matched exactly, and the side question's tool execution count was 0.
- Stopping and restarting the Go service for real and then asking a follow-up: it preserved the 3 previous side question records, answered the assets, markers, and title right away from the persisted snapshot, and did not run the main agent again.
- Using the Grok non-streaming configuration in a new session: it answered the asset and `ATOMIC-0910` exactly, and returned and saved usage (input 11734, output 138, cache_read 11520).

In the asset case the main session read the public first page with WebFetch and Bash/curl, the landing page was `https://id.redhaze.top/home`, and the title the page returned was "红幕科技 RedHaze Group · 全球综合集团门户" (quoted as-is because it is the original text the model returned). Bash only temporarily saved the response to a local test file and performed no remote write. This fact was confirmed separately from the point that "the side question did not execute tools".

Main transcript verification value: `e7e61f135a4a120954b539f357e8c4205d7d5cd7460dcaf3dc0fd066463e1d00`.

**Usage limitation:** Tingly's Grok streaming response did not return usage. When it separately sent `stream_options.include_usage=true` directly to verify, it got HTTP 200, 12 data frames, and 0 usage frames. So the 0 in the streaming tests means the endpoint does not provide usage, and it should not be read as meaning there was no billing. The non-streaming usage and the fixture's failure and cancellation usage were all saved correctly.

## Qwen review

The review model is `qwen-flash`, the OpenAI-compatible interface is `https://dashscope.aliyuncs.com/compatible-mode/v1`, and it returned HTTP 200. It was given the three real side question conversations above, the main session's tool evidence, and the engineering assertions, and it returned `verdict: accept` and `concerns: []`. It judged that the responses matched the asset, marker, and page-read evidence and that the side question's tool refusal was consistent with the constraints. Review usage: prompt 6625, completion 312, total 6937.

The Qwen review scope this time does not include the service restart and non-streaming tests added later. Qwen's generalization of "no writes" is too broad. The main session's curl did in fact create a local response temp file, and that was recorded clearly earlier. Concurrency, 0 tool executions, and transcript isolation are judged by engineering assertions, and the model review only assists in evaluating response quality.
