package context

import (
	"context"
	"strings"
	"testing"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/model"
)

func messages(n int) []model.Message {
	out := make([]model.Message, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, model.Message{MessageRole: "user", Content: "message"})
	}
	return out
}

func TestBuildTrimsHistoryToMaximum(t *testing.T) {
	builder := NewContextBuilder(3, 4000)
	built, err := builder.Build(context.Background(), "as_1", "user-a", "en", messages(10))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(built.Messages) != 3 {
		t.Fatalf("messages = %d, want 3", len(built.Messages))
	}
	if built.TokenEstimate <= 0 {
		t.Fatalf("token estimate = %d", built.TokenEstimate)
	}
}

func TestBuildSelectsLanguageFromHint(t *testing.T) {
	builder := NewContextBuilder(3, 4000)
	tests := map[string]string{
		"kn-IN": "Current language: kn.",
		"hi":    "Current language: hi.",
		"en-IN": "Current language: en.",
		"":      "Current language: en.",
		"fr":    "Current language: en.",
	}
	for hint, want := range tests {
		built, err := builder.Build(context.Background(), "as_1", "user-a", hint, nil)
		if err != nil {
			t.Fatalf("Build(%q): %v", hint, err)
		}
		if !strings.Contains(built.SystemPrompt, want) {
			t.Fatalf("hint %q prompt = %q, want %q", hint, built.SystemPrompt, want)
		}
	}
}

func TestSystemPromptKeepsSafetyInstructions(t *testing.T) {
	builder := NewContextBuilder(3, 4000)
	built, err := builder.Build(context.Background(), "as_1", "user-a", "en", nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, required := range []string{
		"Only use the provided tools",
		"Never make up data",
		"State-changing tools require confirmation",
		"refuse requests involving other vendors/customers",
	} {
		if !strings.Contains(built.SystemPrompt, required) {
			t.Fatalf("system prompt missing %q: %q", required, built.SystemPrompt)
		}
	}
}

func TestToGroqMessagesPrependsSystemAndKeepsToolLinks(t *testing.T) {
	built := &BuiltContext{
		SystemPrompt: "system",
		Messages: []model.Message{
			{MessageRole: "user", Content: "hi"},
			{MessageRole: "tool", Content: "result", ToolName: "update_stock", ToolCallID: "call-1"},
			{MessageRole: "tool", Content: "result", ToolName: "update_stock"},
		},
	}
	msgs := built.ToGroqMessages()
	if len(msgs) != 4 {
		t.Fatalf("messages = %d", len(msgs))
	}
	if msgs[0]["role"] != "system" || msgs[0]["content"] != "system" {
		t.Fatalf("system message = %#v", msgs[0])
	}
	if msgs[2]["tool_call_id"] != "call-1" || msgs[2]["name"] != "update_stock" {
		t.Fatalf("linked tool message = %#v", msgs[2])
	}
	if _, ok := msgs[3]["tool_call_id"]; ok {
		t.Fatalf("unlinked tool message must not include tool_call_id: %#v", msgs[3])
	}
}
