package camoufoxnative

import (
	"context"
	"testing"
	"time"
)

func TestAcquireChatDoesNotReuseWhenSettingsFingerprintChanges(t *testing.T) {
	bound := &chatTab{
		contextID:            "bound",
		model:                "models/gemini-helium",
		conversationKey:      "session-a",
		conversationSystemFP: "system-old",
		conversationToolsFP:  "tools-old",
		conversationLastUsed: time.Now(),
	}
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

	chosen, err := worker.acquireChat(context.Background(), bound.model, "session-a", "system-new", "tools-old", nil)
	if err != nil {
		t.Fatal(err)
	}
	if chosen != clean {
		t.Fatalf("settings fingerprint change reused tab %q, want clean tab", chosen.contextID)
	}
}
