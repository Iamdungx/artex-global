package db

import (
	"testing"
	"unicode"
)

// assertRetestReasonKorean asserts that the retest reason constants contain Hangul and no
// Chinese Han characters (F9). They are concatenated as constants into SQL literal slots in
// FinishFindingRetest and RecoverFindingRetests, so pinning the constants also protects the
// user-visible wording shown in the panel.
func assertRetestReasonKorean(t *testing.T, name, s string) {
	t.Helper()
	if s == "" {
		t.Fatalf("%s: 빈 문자열", name)
	}
	hasHangul := false
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			t.Fatalf("%s: 중국어 한자가 남아 있습니다: %q", name, s)
		}
		if unicode.Is(unicode.Hangul, r) {
			hasHangul = true
		}
	}
	if !hasHangul {
		t.Fatalf("%s: 한글이 없습니다: %q", name, s)
	}
}

// TestFindingRetestReasonsLocalized asserts that the two terminal reason constants stored in the
// finding_retests.error column and exposed as item.error in the retest panel (finding-retest-panel)
// are Korean. They share the column and panel with the sibling reasons (convRetest*) in
// server/conversations.go, so if only one of them is Korean the same panel mixes languages.
func TestFindingRetestReasonsLocalized(t *testing.T) {
	assertRetestReasonKorean(t, "retestNoConclusionReason", retestNoConclusionReason)
	assertRetestReasonKorean(t, "retestServiceRestartReason", retestServiceRestartReason)
}
