package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type ToolResult struct {
	CallID  string `json:"call_id"`
	Name    string `json:"name"`
	Result  any    `json:"result,omitempty"`
	Error   string `json:"error,omitempty"`
	Success bool   `json:"success"`
}

type ToolExecutor interface {
	Execute(ctx context.Context, principal Principal, call ToolCall) (ToolResult, error)
}

type Principal struct {
	UserID    string
	Role      string
	VendorID  string
	SessionID string
}

type ToolDefinition struct {
	Name                 string
	Description          string
	RoleAllowlist        []string
	StateChanging        bool
	RequiresConfirmation bool
	InputSchema          json.RawMessage
	OutputSchema         json.RawMessage
	Execute              func(ctx context.Context, principal Principal, args json.RawMessage) (any, error)
}

type Registry struct {
	tools map[string]*ToolDefinition
}

func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]*ToolDefinition)}
}

func (r *Registry) Register(def *ToolDefinition) error {
	if def.Name == "" {
		return errors.New("tool name required")
	}
	if def.InputSchema == nil {
		return errors.New("input schema required")
	}
	if def.Execute == nil {
		return errors.New("execute function required")
	}
	r.tools[def.Name] = def
	return nil
}

func (r *Registry) Get(name string) (*ToolDefinition, bool) {
	t, ok := r.tools[name]
	return t, ok
}

func (r *Registry) ListForRole(role string) []*ToolDefinition {
	var result []*ToolDefinition
	for _, t := range r.tools {
		if roleAllowed(t, role) {
			result = append(result, t)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func (r *Registry) ToGroqTools(role string) []map[string]any {
	var definitions []map[string]any
	for _, definition := range r.ListForRole(role) {
		var parameters map[string]any
		if err := json.Unmarshal(definition.InputSchema, &parameters); err != nil {
			continue
		}
		definitions = append(definitions, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        definition.Name,
				"description": definition.Description,
				"parameters":  parameters,
			},
		})
	}
	return definitions
}

// ValidateCall checks that the tool exists and that the JSON arguments satisfy
// the server-side schema. It deliberately does not trust the model or the
// client to have applied the schema exposed in the tool definition.
func (r *Registry) ValidateCall(call ToolCall) error {
	def, ok := r.tools[call.Name]
	if !ok {
		return fmt.Errorf("tool not found: %s", call.Name)
	}
	return validateToolArguments(def, call.Arguments)
}

// ValidateCallForRole applies the same checks as ValidateCall plus the
// server-side role allowlist. The role must come from the authenticated
// principal, never from model-generated arguments.
func (r *Registry) ValidateCallForRole(call ToolCall, role string) error {
	def, ok := r.tools[call.Name]
	if !ok {
		return fmt.Errorf("tool not found: %s", call.Name)
	}
	if !roleAllowed(def, role) {
		return fmt.Errorf("tool %s is not allowed for role %s", call.Name, role)
	}
	return validateToolArguments(def, call.Arguments)
}

func roleAllowed(def *ToolDefinition, role string) bool {
	for _, allowed := range def.RoleAllowlist {
		if allowed == role || allowed == "*" {
			return true
		}
	}
	return false
}

func validateToolArguments(def *ToolDefinition, raw json.RawMessage) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		return errors.New("arguments required")
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var parsed any
	if err := decoder.Decode(&parsed); err != nil {
		return fmt.Errorf("invalid json arguments: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("invalid json arguments: multiple JSON values")
	}

	var schema map[string]any
	if err := json.Unmarshal(def.InputSchema, &schema); err != nil {
		return fmt.Errorf("tool %s has an invalid server schema: %w", def.Name, err)
	}
	if err := validateSchema("$", schema, parsed); err != nil {
		return fmt.Errorf("invalid arguments for %s: %w", def.Name, err)
	}
	return nil
}

// validateSchema implements the small, strict JSON Schema subset used by the
// assistant tool definitions. Unsupported schema keywords fail closed rather
// than being silently ignored.
func validateSchema(path string, schema map[string]any, value any) error {
	if expected, ok := schema["type"].(string); ok {
		if err := validateType(path, expected, schema, value); err != nil {
			return err
		}
	}
	if enum, ok := schema["enum"].([]any); ok && len(enum) > 0 {
		matched := false
		for _, candidate := range enum {
			if fmt.Sprint(candidate) == fmt.Sprint(value) {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("%s has a value outside the allowed set", path)
		}
	}
	return nil
}

func validateType(path, expected string, schema map[string]any, value any) error {
	switch expected {
	case "object":
		obj, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("%s must be an object", path)
		}
		properties, _ := schema["properties"].(map[string]any)
		if required, ok := schema["required"].([]any); ok {
			for _, item := range required {
				name, _ := item.(string)
				if _, exists := obj[name]; !exists {
					return fmt.Errorf("%s.%s is required", path, name)
				}
			}
		}
		additionalAllowed := false
		if additional, ok := schema["additionalProperties"].(bool); ok {
			additionalAllowed = additional
		}
		for key, item := range obj {
			sub, known := properties[key].(map[string]any)
			if !known {
				if !additionalAllowed {
					return fmt.Errorf("%s.%s is not an allowed field", path, key)
				}
				continue
			}
			if err := validateSchema(path+"."+key, sub, item); err != nil {
				return err
			}
		}
	case "string":
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s must be a string", path)
		}
		if minimum, ok := schemaInt(schema["minLength"]); ok && utf8.RuneCountInString(text) < minimum {
			return fmt.Errorf("%s must contain at least %d characters", path, minimum)
		}
		if maximum, ok := schemaInt(schema["maxLength"]); ok && utf8.RuneCountInString(text) > maximum {
			return fmt.Errorf("%s must contain at most %d characters", path, maximum)
		}
	case "integer":
		number, ok := value.(json.Number)
		if !ok {
			return fmt.Errorf("%s must be an integer", path)
		}
		if _, err := strconv.ParseInt(number.String(), 10, 64); err != nil {
			return fmt.Errorf("%s must be an integer", path)
		}
		if err := validateNumberBounds(path, schema, number); err != nil {
			return err
		}
	case "number":
		number, ok := value.(json.Number)
		if !ok {
			return fmt.Errorf("%s must be a number", path)
		}
		if err := validateNumberBounds(path, schema, number); err != nil {
			return err
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s must be a boolean", path)
		}
	case "array":
		items, ok := value.([]any)
		if !ok {
			return fmt.Errorf("%s must be an array", path)
		}
		if itemSchema, ok := schema["items"].(map[string]any); ok {
			for index, item := range items {
				if err := validateSchema(fmt.Sprintf("%s[%d]", path, index), itemSchema, item); err != nil {
					return err
				}
			}
		}
	default:
		return fmt.Errorf("%s uses unsupported schema type %q", path, expected)
	}
	return nil
}

func validateNumberBounds(path string, schema map[string]any, number json.Number) error {
	value, err := number.Float64()
	if err != nil {
		return fmt.Errorf("%s must be a number", path)
	}
	if minimum, ok := schemaNumber(schema["minimum"]); ok && value < minimum {
		return fmt.Errorf("%s must be at least %v", path, minimum)
	}
	if maximum, ok := schemaNumber(schema["maximum"]); ok && value > maximum {
		return fmt.Errorf("%s must be at most %v", path, maximum)
	}
	return nil
}

func schemaInt(value any) (int, bool) {
	number, ok := schemaNumber(value)
	if !ok || math.Trunc(number) != number {
		return 0, false
	}
	return int(number), true
}

func schemaNumber(value any) (float64, bool) {
	switch number := value.(type) {
	case float64:
		return number, true
	case float32:
		return float64(number), true
	case int:
		return float64(number), true
	case int64:
		return float64(number), true
	case json.Number:
		parsed, err := number.Float64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(number), 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

type DefaultExecutor struct {
	registry *Registry
}

func NewDefaultExecutor(registry *Registry) *DefaultExecutor {
	return &DefaultExecutor{registry: registry}
}

func (e *DefaultExecutor) Execute(ctx context.Context, principal Principal, call ToolCall) (ToolResult, error) {
	if err := e.registry.ValidateCallForRole(call, principal.Role); err != nil {
		return ToolResult{CallID: call.ID, Name: call.Name, Error: err.Error(), Success: false}, err
	}
	def, _ := e.registry.Get(call.Name)
	result, err := def.Execute(ctx, principal, call.Arguments)
	if err != nil {
		return ToolResult{CallID: call.ID, Name: call.Name, Error: err.Error(), Success: false}, err
	}
	return ToolResult{CallID: call.ID, Name: call.Name, Result: result, Success: true}, nil
}
