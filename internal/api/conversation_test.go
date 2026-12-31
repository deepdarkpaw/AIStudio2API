package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Mag1cFall/AIStudio2API/internal/aistudio"
)

func TestConversationKeyHeaderPriorityAndNamespace(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader("{}"))
	req.Header.Set("X-Session-ID", "generic")
	req.Header.Set("session-id", "codex-session")
	req = req.WithContext(aistudio.ContextWithAPIKey(req.Context(), "secret"))

	key := conversationKeyFromRequest(req)
	if !strings.HasPrefix(key, "header:codex-session:") {
		t.Fatalf("key=%q, want codex session namespace", key)
	}
}

func TestConversationKeyRejectsConflictingHeaderVariants(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader("{}"))
	req.Header["Session-Id"] = []string{"one"}
	req.Header["session_id"] = []string{"two"}
	if key := conversationKeyFromRequest(req); key != "" {
		t.Fatalf("conflicting headers produced key %q", key)
	}
}

func TestConversationKeyDoesNotUseRequestIDHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader("{}"))
	req.Header.Set("X-Client-Request-Id", "per-request")
	if key := conversationKeyFromRequest(req); key != "" {
		t.Fatalf("request id produced conversation key %q", key)
	}
}

func TestConversationKeyIsBoundToPrincipal(t *testing.T) {
	one := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader("{}"))
	one.Header.Set("x-opencode-session", "same")
	one = one.WithContext(aistudio.ContextWithAPIKey(one.Context(), "key-one"))
	two := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader("{}"))
	two.Header.Set("x-opencode-session", "same")
	two = two.WithContext(aistudio.ContextWithAPIKey(two.Context(), "key-two"))
	if conversationKeyFromRequest(one) == conversationKeyFromRequest(two) {
		t.Fatal("same client session id crossed API-key principals")
	}
}
