package server

import "testing"

// Regression guard test keeping the work-agent count setting validation error message in
// manager.go in Korean. Korean detection reuses F3a's assertKoreanError (Hangul present, zero
// Chinese Han). The SetWorkers(n<=0) branch returns before reaching m.pg.SetSetting, so it can
// actually be driven on this host with an empty Manager and no DB. Fails if someone reverts this
// literal to Chinese.
//
// Call graph decision (see the errWorkersPositive constant comment): this message is user-only,
// exposed only through the settings PUT handler (server.go:3512 → writeErr 400), and has no
// agent tool (actool) path, so it is not brain input. The startup recovery error at line 384 of
// the same file is an operator startup log and outside F3b scope (original preserved), so it is
// not covered by this test.
func TestSetWorkersErrorLocalized(t *testing.T) {
	err := (&Manager{}).SetWorkers(0)
	if err == nil {
		t.Fatal("워크 에이전트 수 0 은 거부되어야 합니다")
	}
	assertKoreanError(t, "set_workers_nonpositive", err.Error())
}
