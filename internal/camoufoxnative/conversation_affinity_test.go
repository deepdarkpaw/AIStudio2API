package camoufoxnative

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestAcquireChatKeepsConversationAffinity(t *testing.T) {
	firstTab := &chatTab{contextID: "first", model: "models/gemini-helium"}
	secondTab := &chatTab{contextID: "second", model: "models/gemini-helium"}
	worker := &Worker{
		tabs:  map[string]*tabUse{"first": {}, "second": {}},
		chats: []*chatTab{firstTab, secondTab},
	}
	cleanup := func() {
		worker.mu.Lock()
		for _, tab := range worker.chats {
			stopConversationExpiryLocked(tab)
			stopExtraTabTimer(tab)
		}
		worker.mu.Unlock()
	}
	defer cleanup()

	first, err := worker.acquireChat(context.Background(), firstTab.model, "session-a", "system-a", "tools-a", nil)
	if err != nil {
		t.Fatal(err)
	}
	worker.mu.Lock()
	first.busy = false
	first.conversationLastUsed = time.Now()
	worker.scheduleConversationExpiryLocked(first)
	worker.mu.Unlock()

	reused, err := worker.acquireChat(context.Background(), firstTab.model, "session-a", "system-a", "tools-a", nil)
	if err != nil {
		t.Fatal(err)
	}
	if reused != firstTab {
		t.Fatalf("same session chose tab %q, want %q", reused.contextID, firstTab.contextID)
	}
	worker.mu.Lock()
	reused.busy = false
	worker.mu.Unlock()

	other, err := worker.acquireChat(context.Background(), firstTab.model, "session-b", "system-a", "tools-a", nil)
	if err != nil {
		t.Fatal(err)
	}
	if other != secondTab {
		t.Fatalf("different session chose tab %q, want %q", other.contextID, secondTab.contextID)
	}
}

func TestAcquireChatMatchesImplicitHistoryBinding(t *testing.T) {
	firstTab := &chatTab{contextID: "first", model: "models/gemini-helium", contents: []json.RawMessage{json.RawMessage(`first`), json.RawMessage(`assistant`)}, conversationImplicit: true}
	secondTab := &chatTab{contextID: "second", model: "models/gemini-helium"}
	worker := &Worker{
		tabs:  map[string]*tabUse{"first": {}, "second": {}},
		chats: []*chatTab{firstTab, secondTab},
	}
	defer func() {
		worker.mu.Lock()
		for _, tab := range worker.chats {
			stopConversationExpiryLocked(tab)
			stopExtraTabTimer(tab)
		}
		worker.mu.Unlock()
	}()

	chosen, err := worker.acquireChat(context.Background(), firstTab.model, "", "", "", slicesCloneRaw(firstTab.contents))
	if err != nil {
		t.Fatal(err)
	}
	if chosen != firstTab {
		t.Fatalf("history continuation chose tab %q, want %q", chosen.contextID, firstTab.contextID)
	}
}

func slicesCloneRaw(values []json.RawMessage) []json.RawMessage {
	return append([]json.RawMessage(nil), values...)
}

func TestAcquireChatDoesNotUseBoundTabForNewSession(t *testing.T) {
	bound := &chatTab{contextID: "bound", model: "models/gemini-helium", conversationKey: "session-a", contents: []json.RawMessage{json.RawMessage(`[]`)}}
	clean := &chatTab{contextID: "clean", model: "models/gemini-helium"}
	worker := &Worker{
		tabs:  map[string]*tabUse{"bound": {}, "clean": {}},
		chats: []*chatTab{bound, clean},
	}
	defer func() {
		worker.mu.Lock()
		for _, tab := range worker.chats {
			stopConversationExpiryLocked(tab)
			stopExtraTabTimer(tab)
		}
		worker.mu.Unlock()
	}()

	chosen, err := worker.acquireChat(context.Background(), bound.model, "session-b", "system-b", "tools-b", nil)
	if err != nil {
		t.Fatal(err)
	}
	if chosen != clean {
		t.Fatalf("new session reused bound tab %q", chosen.contextID)
	}
}
