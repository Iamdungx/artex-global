package server

import (
	"context"
	"testing"

	"github.com/Autumn-27/artex/db"
)

// Regression guard test keeping the transport config validation error messages connectMCP returns
// in mcpdiscover.go in Korean. All four error paths (stdio command missing, http URL missing, sse
// URL missing, unknown transport) return before actually dialing the server, so connectMCP is
// called directly with no DB or network and the returned text is verified. Korean detection reuses
// F3a's assertKoreanError (Hangul present, zero Chinese Han). The transport enum (stdio/http/sse)
// and URL are wire identifiers, so they stay ASCII and do not trip the Han check. If someone
// reverts these messages to Chinese, the constant pinning and the real path both fail.
func TestConnectMCPErrorsLocalized(t *testing.T) {
	// Constant pinning
	for _, c := range []struct{ label, msg string }{
		{"stdio_no_command", errMCPStdioNoCommand},
		{"http_no_url", errMCPHTTPNoURL},
		{"sse_no_url", errMCPSSENoURL},
		{"unknown_transport", errMCPUnknownTransportFmt},
	} {
		assertKoreanError(t, c.label, c.msg)
	}

	// Real path: all four rejection branches return before dial.
	for _, c := range []struct {
		label string
		srv   *db.MCPServer
	}{
		{"stdio_missing_command", &db.MCPServer{Transport: "stdio", Command: ""}},
		{"http_missing_url", &db.MCPServer{Transport: "http", URL: ""}},
		{"sse_missing_url", &db.MCPServer{Transport: "sse", URL: ""}},
		{"unknown_transport_path", &db.MCPServer{Transport: "websocket"}},
	} {
		_, err := connectMCP(context.Background(), c.srv)
		if err == nil {
			t.Fatalf("%s: 오류가 없습니다(검증을 통과함)", c.label)
		}
		assertKoreanError(t, c.label, err.Error())
	}
}
