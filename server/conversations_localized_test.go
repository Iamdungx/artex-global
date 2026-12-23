package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Regression guard test keeping the conversation (chat) API error responses in
// conversations.go in Korean. Korean detection reuses F3a's assertKoreanError (Hangul
// present, zero Chinese Han).

// TestConversationErrorConstantsLocalized asserts that all 12 response constants are Korean.
// The handlers pass through s.pg(w) (DB) first and cannot run to completion on this host
// without a DB, so the constants themselves are asserted (auth.go precedent). Format strings
// containing %d are filled with real arguments and the final text is checked.
func TestConversationErrorConstantsLocalized(t *testing.T) {
	cases := []struct {
		name string
		msg  string
	}{
		{"request_too_large", convErrRequestTooLarge},
		{"agent_key_empty", convErrAgentKeyEmpty},
		{"agent_key_too_long", fmt.Sprintf(convErrAgentKeyTooLong, maxConversationAgentKeyRunes)},
		{"agent_not_found", convErrAgentNotFound},
		{"llm_profile", convErrLLMProfile},
		{"title_too_long", fmt.Sprintf(convErrTitleTooLong, maxConversationTitleRunes)},
		{"title_or_pinned", convErrTitleOrPinned},
		{"title_empty", convErrTitleEmpty},
		{"bad_conv_id", convErrBadConvID},
		{"ids_count", fmt.Sprintf(convErrIDsCount, maxConversationDeleteBatch)},
		{"message_empty", convErrMessageEmpty},
		{"busy", convErrBusy},
	}
	for _, c := range cases {
		assertKoreanError(t, c.name, c.msg)
	}
}

// TestDecodeConversationRequestTooLargeLocalized checks the request-body-too-large path down
// to the actual HTTP response body. decodeConversationRequest is a package function that does
// not go through Server (DB), so it runs without a DB, and this confirms the constant really
// reaches the response (body too large → 413 + Korean text).
func TestDecodeConversationRequestTooLargeLocalized(t *testing.T) {
	// Valid JSON body exceeding the 64KB limit. MaxBytesReader returns the limit error mid-read.
	body := `{"title":"` + strings.Repeat("a", maxConversationRequestBytes+1024) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/conversations", strings.NewReader(body))
	rec := httptest.NewRecorder()
	var dst struct {
		Title string `json:"title"`
	}
	if decodeConversationRequest(rec, req, &dst) {
		t.Fatal("본문이 한도를 넘었는데 decodeConversationRequest 가 true 를 돌려줬다")
	}
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("상태 코드 = %d, 기대 = %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("응답 JSON 파싱 실패: %v (본문=%q)", err, rec.Body.String())
	}
	if resp.Error != convErrRequestTooLarge {
		t.Fatalf("응답 error = %q, 기대 = %q", resp.Error, convErrRequestTooLarge)
	}
	assertKoreanError(t, "decode.too_large.response", resp.Error)
}

// TestConversationDefaultTitlesLocalized asserts that the two default conversation title
// constants (F8) are Korean and distinct. convDefaultTitle is both the creation default and
// the sentinel for the auto-title branch, so reverting to the Chinese "新对话" would show
// Chinese in the conversation list and delete dialog.
func TestConversationDefaultTitlesLocalized(t *testing.T) {
	assertKoreanError(t, "default_title", convDefaultTitle)
	assertKoreanError(t, "attachment_title", convAttachmentTitle)
	if convDefaultTitle == convAttachmentTitle {
		t.Fatal("기본 제목과 첨부 기본 제목이 같으면 안 된다")
	}
}

// TestIsDefaultConversationTitle pins the auto-title branch decision. The creation default
// (convDefaultTitle) and an empty title are auto-title targets; a user-set title is not.
// Since the creation default and the sentinel are the same constant, this prevents the
// regression where drift leaves the auto title unset.
func TestIsDefaultConversationTitle(t *testing.T) {
	if !isDefaultConversationTitle("") {
		t.Fatal("빈 제목은 자동 제목 대상이어야 한다")
	}
	if !isDefaultConversationTitle(convDefaultTitle) {
		t.Fatalf("생성 기본값 %q 는 자동 제목 대상이어야 한다", convDefaultTitle)
	}
	if isDefaultConversationTitle("사용자가 지은 제목") {
		t.Fatal("사용자가 지은 제목은 자동 제목 대상이 아니어야 한다")
	}
}

// TestConversationRetestReasonsLocalized asserts that the three retest termination reason
// constants (F9) are Korean. These values are stored in the finding_retests.error column and
// exposed as the retest panel's item.error, so reverting to Chinese would show Chinese
// reasons in the panel.
func TestConversationRetestReasonsLocalized(t *testing.T) {
	assertKoreanError(t, "retest_failed_to_start", convRetestFailedToStart)
	assertKoreanError(t, "retest_status_read_failed", convRetestStatusReadFailed)
	assertKoreanError(t, "retest_stopped_or_closed", convRetestStoppedOrClosed)
}

// TestTranscriptErrorSummaryLocalized pins the activity transcript error wrapper (F9). The two
// callers, the chat turn (no label) and the task main agent (the "main agent" label), must both come
// out in the same "(…error: …)" shape, the inner err text must be preserved as-is, and the
// wrapper must contain no Chinese Han or full-width punctuation.
func TestTranscriptErrorSummaryLocalized(t *testing.T) {
	cases := []struct {
		name  string
		label string
		errm  string
		want  string
	}{
		{"chat_turn", "", "connection reset", "(오류: connection reset)"},
		{"main_agent", "메인 에이전트", "connection reset", "(메인 에이전트 오류: connection reset)"},
	}
	for _, c := range cases {
		got := transcriptErrorSummary(c.label, c.errm)
		if got != c.want {
			t.Fatalf("%s: transcriptErrorSummary = %q, 기대 = %q", c.name, got, c.want)
		}
		if !strings.Contains(got, c.errm) {
			t.Fatalf("%s: err 원문이 보존되지 않았습니다: %q", c.name, got)
		}
		// Check that full-width parentheses and colon were replaced with ASCII (F1·fluent-korean policy).
		if strings.ContainsAny(got, "（）：") {
			t.Fatalf("%s: 전각 부호가 남아 있습니다: %q", c.name, got)
		}
		// The wrapper label must contain Hangul and no Chinese Han (the err text is not under
		// test and is fixed as ASCII). A chat turn with no label still contains the Korean error word.
		wrapper := strings.ReplaceAll(got, c.errm, "")
		assertKoreanError(t, c.name+".wrapper", wrapper)
	}
}
