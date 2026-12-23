package server

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Autumn-27/artex/db"
)

// Regression guard test keeping the "user-facing" messages among engine.go's task control and
// intent intervention errors in Korean. Korean detection reuses F3a's assertKoreanError
// (Hangul present, zero Chinese Han).
//
// Call graph decision (see the constant block comment in engine.go):
//   - ControlWork's four errors (no running work, already being controlled, finish-wait
//     cancelled, finish-wait timeout) → applyIntentControl(task_control.go) →
//     controlIntent(server.go:1236) → writeErr 409. User-only and never reaches the agent
//     tool (actool) path.
//   - runDetachedIntent's two errors (Worker not ready, resume CAS conflict) →
//     sendWorkerMessage(intent_intervention.go:147) → writeErr. User-only.
//   - Conversely, the Chinese in SteerWork·KillWork (steer_work·kill_work tools,
//     actool.Errorf) and transitionIntentState (internal state transition log) is brain input
//     and log material, so it is preserved and out of scope for this test.

// TestControlWorkNoRunningWorkErrorLocalized drives ControlWork directly with no DB or engine to
// check that it actually returns a Korean error when no work is running. The run==nil branch
// only looks at the e.work map, so NewEngine(nil) reaches the end. Since it wraps the
// errWorkControlConflict sentinel with %w, this also checks that the errors.Is relationship is
// preserved. Fails if someone reverts this literal to Chinese.
func TestControlWorkNoRunningWorkErrorLocalized(t *testing.T) {
	e := NewEngine(nil)
	err := e.ControlWork(context.Background(), 42, "pause")
	if err == nil {
		t.Fatal("실행 중 work 가 없는데 ControlWork 가 nil 을 반환했습니다")
	}
	if !errors.Is(err, errWorkControlConflict) {
		t.Fatalf("errors.Is(err, errWorkControlConflict) = false, err=%v", err)
	}
	assertKoreanError(t, "control_work_no_running", err.Error())
}

// TestEngineUserFacingErrorsLocalized pins the remaining user-facing format strings that are
// hard to drive to completion because they sit behind engine/DB gates or goroutine timing
// (same approach as the gated paths in finding_retests and finding_traffic). Format strings are
// filled with representative arguments before checking.
func TestEngineUserFacingErrorsLocalized(t *testing.T) {
	for _, c := range []struct {
		label, msg string
	}{
		{"work_control_busy", fmt.Errorf(errWorkControlBusyFmt, errWorkControlConflict, int64(42), "pause").Error()},
		{"work_control_wait", fmt.Errorf(errWorkControlWaitFmt, int64(42), "pause", context.DeadlineExceeded).Error()},
		{"detached_worker_not_ready", errDetachedWorkerNotReady},
		{"detached_state_conflict", fmt.Errorf(errIntentCtrlStateConflictFmt, db.ErrIntentStateConflict).Error()},
	} {
		assertKoreanError(t, c.label, c.msg)
	}
}
