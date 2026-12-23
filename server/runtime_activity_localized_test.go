package server

import (
	"fmt"
	"strings"
	"testing"
)

// Regression guard test keeping the "display-only" runtime activity summary constants in engine.go,
// engine_timeout.go, and goals.go in Korean. These summaries are exposed in the dashboard activity
// transcript but carry no node_id (task-scoped), so they are never read back into any agent context
// — the feedback path (planner.workerOutput·get_worker_output tool) selects only 'result'/'text'
// activities by intent scope (node_id). So translating them to Korean does not touch brain input
// (BRIEF boundary #1). Conversely, summaries fed back to the brain (the seed intent summary
// `完成任务目标…`, the default description `未命名任务`, etc.) keep their original text and are out of
// scope for this test. Korean detection reuses assertKoreanError (Hangul present, zero Chinese Han,
// intercept_archive_localized_test.go). [[G132]]
func TestRuntimeActivitySummariesLocalized(t *testing.T) {
	// Fixed summaries with no format arguments: they must be Korean as-is.
	plain := map[string]string{
		"goalless_task_done": goallessTaskDoneSummary,
		"goal_breakdown_r0":  goalBreakdownRound0Summary,
		"queued_no_llm":      queuedNoLLMSummary,
		"queued_fifo":        queuedFIFOSummary,
	}
	for label, msg := range plain {
		assertKoreanError(t, label, msg)
	}

	// %d format strings: check that the format argument survives, the formatted result is also Korean,
	// and the number is actually reflected.
	fmtCases := map[string]string{
		"planner_round":       plannerRoundSummaryFmt,
		"timeout_final_round": timeoutFinalRoundSummaryFmt,
		"queued_conc_limit":   queuedConcurrencyLimitSummaryFmt,
	}
	for label, f := range fmtCases {
		if !strings.Contains(f, "%d") {
			t.Fatalf("%s: 포맷 인자 %%d 가 사라졌습니다: %q", label, f)
		}
		got := fmt.Sprintf(f, 7)
		assertKoreanError(t, label, got)
		if !strings.Contains(got, "7") {
			t.Fatalf("%s: 포맷 인자가 결과에 반영되지 않았습니다: %q", label, got)
		}
	}
}
