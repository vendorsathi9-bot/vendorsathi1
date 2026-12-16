package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func testRegistry(t *testing.T, called *bool) *Registry {
	t.Helper()
	registry := NewRegistry()
	err := registry.Register(&ToolDefinition{
		Name:          "search_products",
		Description:   "Search the authenticated vendor's products.",
		RoleAllowlist: []string{"vendor"},
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"query":{"type":"string","minLength":1,"maxLength":120},
				"limit":{"type":"integer","minimum":1,"maximum":50}
			},
			"required":["query"]
		}`),
		Execute: func(_ context.Context, _ Principal, _ json.RawMessage) (any, error) {
			*called = true
			return map[string]any{"ok": true}, nil
		},
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return registry
}

func TestValidateCallForRoleRejectsUnauthorizedRoleAndInvalidArguments(t *testing.T) {
	var called bool
	registry := testRegistry(t, &called)

	tests := []struct {
		name string
		call ToolCall
		role string
		want string
	}{
		{
			name: "valid",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"query":"rice","limit":5}`)},
			role: "vendor",
		},
		{
			name: "wrong role",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"query":"rice"}`)},
			role: "customer",
			want: "not allowed for role",
		},
		{
			name: "unknown tool",
			call: ToolCall{Name: "delete_everything", Arguments: json.RawMessage(`{}`)},
			role: "vendor",
			want: "tool not found",
		},
		{
			name: "missing required field",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"limit":5}`)},
			role: "vendor",
			want: "$.query is required",
		},
		{
			name: "unknown field",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"query":"rice","vendor_id":"other"}`)},
			role: "vendor",
			want: "is not an allowed field",
		},
		{
			name: "limit below minimum",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"query":"rice","limit":0}`)},
			role: "vendor",
			want: "at least 1",
		},
		{
			name: "non-integer number",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"query":"rice","limit":1.5}`)},
			role: "vendor",
			want: "must be an integer",
		},
		{
			name: "wrong type",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"query":5}`)},
			role: "vendor",
			want: "$.query must be a string",
		},
		{
			name: "malformed json",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"query":`)},
			role: "vendor",
			want: "invalid json",
		},
		{
			name: "empty query",
			call: ToolCall{Name: "search_products", Arguments: json.RawMessage(`{"query":""}`)},
			role: "vendor",
			want: "at least 1 characters",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := registry.ValidateCallForRole(test.call, test.role)
			if test.want == "" {
				if err != nil {
					t.Fatalf("expected valid call, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}
}

func TestDefaultExecutorEnforcesRoleBeforeExecuting(t *testing.T) {
	var called bool
	registry := testRegistry(t, &called)
	executor := NewDefaultExecutor(registry)

	_, err := executor.Execute(context.Background(), Principal{UserID: "user-1", Role: "customer"}, ToolCall{
		Name:      "search_products",
		Arguments: json.RawMessage(`{"query":"rice"}`),
	})
	if err == nil {
		t.Fatal("expected unauthorized role to be rejected")
	}
	if called {
		t.Fatal("tool executed despite unauthorized role")
	}

	result, err := executor.Execute(context.Background(), Principal{UserID: "user-1", Role: "vendor"}, ToolCall{
		ID:        "call-1",
		Name:      "search_products",
		Arguments: json.RawMessage(`{"query":"rice"}`),
	})
	if err != nil {
		t.Fatalf("authorized call failed: %v", err)
	}
	if !called || !result.Success {
		t.Fatalf("authorized call did not execute: %+v", result)
	}
}
