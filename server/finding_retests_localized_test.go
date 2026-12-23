package server

import "testing"

// Regression guard test keeping the user-facing HTTP error response messages in
// finding_retests.go in Korean. Korean detection reuses F3a's assertKoreanError (Hangul
// present, zero Chinese Han). The startFindingRetest handler returning the four messages passes
// the s.pg(w) (DB) gate at the very start, so it cannot run to completion on this host without a
// DB, and the constants themselves are pinned (same approach as the DB-gated paths in
// finding_traffic, goals_api, and notify_api). Fails if someone reverts these literals to Chinese.
//
// The tool descriptions (get_finding_retest_context·record_finding_retest_result), parameter
// descriptions, actool.Errorf (no-round-linked notice), and seedFindingRetester's DB seed agent
// name, profile, and note are brain input the agent reads or seed data, so they intentionally
// keep the original (Chinese) text and are not assertions of this test (see the constant block
// comment in finding_retests.go).
func TestFindingRetestErrorsLocalized(t *testing.T) {
	for _, c := range []struct {
		label, msg string
	}{
		{"notes_too_long", errFindingRetestNotesTooLong},
		{"agent_missing", errFindingRetestAgentMissing},
		{"tool_required", errFindingRetestToolRequired},
		{"service_stopping", errFindingRetestServiceStopping},
	} {
		assertKoreanError(t, c.label, c.msg)
	}
}
