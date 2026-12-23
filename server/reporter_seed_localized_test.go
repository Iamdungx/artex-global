package server

import "testing"

// TestReporterSeedLabelsLocalized is a regression guard test keeping the display-only labels of the
// seeded reporter agent (reporterAgentName·reporterAgentDescription) in Korean. These two strings are
// rendered only in the system/agents UI through `agentDTO` (server_mgmt.go) and enter neither any
// agent system prompt (renderSystem assembles only key→segment[A] agent.ReporterDefaultPrompt) nor
// model-based agent selection (the reporter trigger is OnToolCall·deterministic, based on the
// report_finding tool call) — they are pure UI labels. So translating them to Korean does not touch
// BRIEF boundary #1 (do not translate the brain). Conversely, the reporter's brain body
// (agent.ReporterDefaultPrompt) and the trigger injection message (reporterToolCallMessage) are model
// input, so their Chinese original is preserved and they are out of scope for this test. Korean
// detection reuses assertKoreanError (Hangul present, zero Chinese Han,
// intercept_archive_localized_test.go). [[F35]] [[G133]]
func TestReporterSeedLabelsLocalized(t *testing.T) {
	assertKoreanError(t, "reporter_name", reporterAgentName)
	assertKoreanError(t, "reporter_description", reporterAgentDescription)
}
