package api

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Mag1cFall/AIStudio2API/internal/aistudio"
)

const maxConversationHeaderBytes = 1024

type conversationHeaderGroup struct {
	source string
	names  []string
}

var conversationHeaderGroups = []conversationHeaderGroup{
	{source: "claude", names: []string{"x-claude-code-session-id", "x-claude-session-id"}},
	{source: "opencode", names: []string{"x-opencode-session", "x-opencode-session-id"}},
	{source: "affinity", names: []string{"x-session-affinity", "x-acp-session"}},
	{source: "codex-session", names: []string{"session-id", "session_id"}},
	{source: "codex-thread", names: []string{"thread-id", "thread_id"}},
	{source: "conversation", names: []string{"x-conversation-id", "conversation_id"}},
	{source: "generic", names: []string{"x-session-id"}},
}

// conversationKeyFromRequest extracts a stable, namespaced affinity key from client headers.
// Invalid or conflicting headers fail closed by returning an empty key rather than merging sessions.
func conversationKeyFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	for _, group := range conversationHeaderGroups {
		value, present, valid := requestHeaderValue(r.Header, group.names...)
		if !present {
			continue
		}
		if !valid {
			return ""
		}
		return namespacedConversationKey(group.source, value, conversationPrincipal(r))
	}
	return ""
}

func requestHeaderValue(header http.Header, names ...string) (value string, present, valid bool) {
	for key, values := range header {
		matched := false
		for _, name := range names {
			if strings.EqualFold(key, name) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		for _, raw := range values {
			normalized, ok := normalizeConversationID(raw)
			if !ok {
				return "", true, false
			}
			if !present {
				value, present = normalized, true
				continue
			}
			if value != normalized {
				return "", true, false
			}
		}
	}
	return value, present, true
}

func normalizeConversationID(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > maxConversationHeaderBytes || !utf8.ValidString(value) {
		return "", false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	return value, true
}

func conversationPrincipal(r *http.Request) string {
	principal := aistudio.APIKeyFromContext(r.Context())
	if principal == "" {
		for _, candidate := range []string{
			r.Header.Get("X-API-Key"),
			r.Header.Get("X-Goog-API-Key"),
			bearerToken(r.Header.Get("Authorization")),
		} {
			if candidate = strings.TrimSpace(candidate); candidate != "" {
				principal = candidate
				break
			}
		}
	}
	if principal == "" {
		principal = "anonymous"
	}
	return principal
}

func namespacedConversationKey(source, value, principal string) string {
	sum := sha256.Sum256([]byte(source + "\x00" + principal + "\x00" + value))
	return "header:" + source + ":" + hex.EncodeToString(sum[:])
}
