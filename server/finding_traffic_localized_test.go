package server

import "testing"

// Regression guard test keeping the user-facing HTTP error response messages in
// finding_traffic.go in Korean. Korean detection reuses F3a's assertKoreanError (Hangul present,
// zero Chinese Han). The paths returning the four messages (findingTrafficAccess·
// bindFindingTraffic·editFindingTraffic) all sit behind the s.m.pg.GetFinding (DB) gate and
// cannot run to completion on this host without a DB, so the constants themselves are pinned
// (same approach as the DB-gated paths in goals_api and notify_api). Fails if someone reverts
// these literals to Chinese.
//
// readEvidencePreview's errors.New (offset/length validation), the binary body placeholder, and
// the roTool("get_finding_traffic") tool description are brain input fed back as agent tool
// results, so they intentionally keep the original (Chinese) text and are not assertions of this
// test.
func TestFindingTrafficErrorsLocalized(t *testing.T) {
	for _, c := range []struct {
		label, msg string
	}{
		{"inherited_readonly", errFindingTrafficInheritedReadonly},
		{"select_required", errFindingTrafficSelectRequired},
		{"version_required", errFindingTrafficVersionRequired},
		{"binding_ids_required", errFindingTrafficBindingIDsRequired},
	} {
		assertKoreanError(t, c.label, c.msg)
	}
}
