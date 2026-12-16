package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
)

func registeredVendorRegistry(t *testing.T) *Registry {
	t.Helper()
	registry := NewRegistry()
	// Registration only captures the dependencies; tool execution is not
	// exercised here. Safety properties are metadata on the definitions.
	RegisterVendorTools(registry, nil, audit.Logger{})
	return registry
}

func TestRegisteredVendorToolsRequireConfirmationBeforeStateChanges(t *testing.T) {
	registry := registeredVendorRegistry(t)

	expected := map[string]bool{
		"search_vendor_products":   false,
		"get_vendor_product":       false,
		"update_stock":             true,
		"set_product_availability": true,
	}
	if len(registry.ListForRole("vendor")) != len(expected) {
		t.Fatalf("registered tools = %d, want %d", len(registry.ListForRole("vendor")), len(expected))
	}

	for name, stateChanging := range expected {
		definition, ok := registry.Get(name)
		if !ok {
			t.Fatalf("tool %s is not registered", name)
		}
		if definition.StateChanging != stateChanging {
			t.Fatalf("%s state_changing = %v, want %v", name, definition.StateChanging, stateChanging)
		}
		if stateChanging && !definition.RequiresConfirmation {
			t.Fatalf("%s changes state without requiring confirmation", name)
		}
		if !stateChanging && definition.RequiresConfirmation {
			t.Fatalf("%s is read-only but requires confirmation", name)
		}
		for _, role := range definition.RoleAllowlist {
			if role != "vendor" {
				t.Fatalf("%s allows unexpected role %q", name, role)
			}
		}
	}
}

func TestRegisteredVendorToolsAreHiddenFromOtherRoles(t *testing.T) {
	registry := registeredVendorRegistry(t)

	if got := registry.ListForRole("customer"); len(got) != 0 {
		t.Fatalf("customer tools = %d, want 0", len(got))
	}
	if got := registry.ListForRole("agent"); len(got) != 0 {
		t.Fatalf("agent tools = %d, want 0", len(got))
	}
	if got := registry.ToGroqTools("customer"); len(got) != 0 {
		t.Fatalf("customer groq tools = %d, want 0", len(got))
	}
	if got := registry.ToGroqTools("vendor"); len(got) != 4 {
		t.Fatalf("vendor groq tools = %d, want 4", len(got))
	}
}

func TestRegisteredVendorToolSchemasRejectCrossVendorOverrides(t *testing.T) {
	registry := registeredVendorRegistry(t)

	for _, call := range []ToolCall{
		{Name: "update_stock", Arguments: json.RawMessage(`{"product_id":"p-1","stock_quantity":5,"vendor_id":"other"}`)},
		{Name: "set_product_availability", Arguments: json.RawMessage(`{"product_id":"p-1","available":false,"user_id":"other"}`)},
		{Name: "search_vendor_products", Arguments: json.RawMessage(`{"query":"rice","vendor_id":"other"}`)},
	} {
		err := registry.ValidateCallForRole(call, "vendor")
		if err == nil || !strings.Contains(err.Error(), "not an allowed field") {
			t.Fatalf("%s should reject extra ownership fields, got %v", call.Name, err)
		}
	}
}

func TestRegisteredVendorToolSchemasRejectInvalidStateChanges(t *testing.T) {
	registry := registeredVendorRegistry(t)

	tests := []struct {
		call ToolCall
		want string
	}{
		{
			call: ToolCall{Name: "update_stock", Arguments: json.RawMessage(`{"product_id":"p-1","stock_quantity":-1}`)},
			want: "at least 0",
		},
		{
			call: ToolCall{Name: "update_stock", Arguments: json.RawMessage(`{"product_id":"","stock_quantity":5}`)},
			want: "at least 1 characters",
		},
		{
			call: ToolCall{Name: "set_product_availability", Arguments: json.RawMessage(`{"product_id":"p-1"}`)},
			want: "available is required",
		},
		{
			call: ToolCall{Name: "set_product_availability", Arguments: json.RawMessage(`{"product_id":"p-1","available":"yes"}`)},
			want: "must be a boolean",
		},
	}

	for _, test := range tests {
		err := registry.ValidateCallForRole(test.call, "vendor")
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Fatalf("%s: expected %q, got %v", test.call.Name, test.want, err)
		}
	}
}
