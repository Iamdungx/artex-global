package server

import "testing"

// Regression guard test keeping the task resume (admitPausedTask) precondition validation error
// messages in goals.go in Korean. Korean detection reuses F3a's assertKoreanError (Hangul
// present, zero Chinese Han). The admitTaskWhen(requirePaused=true) path returning the two
// messages passes the s.concMu lock, then s.m.Task(), s.engine.IsDeleting(), and the
// beginTaskOperation() engine gate, so it cannot run to completion on this host without a DB or
// engine, and the constants themselves are pinned (same approach as the gated paths in
// finding_retests and finding_traffic). Fails if someone reverts these literals to Chinese.
//
// Call graph decision (see the constant block comment in goals.go): the two messages are
// user-only, exposed only through task control responses, single (server.go:1194 → writeErr 409)
// and batch (task_control.go:298 → items[].error). The orchestrator path (orchestration.go:343)
// is fixed to action="pause" and never reaches resume validation, so this is not brain input.
func TestGoalResumeErrorsLocalized(t *testing.T) {
	for _, c := range []struct {
		label, msg string
	}{
		{"resume_terminal", errGoalResumeTerminal},
		{"resume_not_paused", errGoalResumeNotPaused},
	} {
		assertKoreanError(t, c.label, c.msg)
	}
}
