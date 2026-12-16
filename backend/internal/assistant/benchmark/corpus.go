// Package benchmark stores the voice-assistant benchmark corpus and evaluates
// captured model predictions against the Phase 8 release gates.
//
// The corpus is data-only. Running the model against it requires a verified
// Groq account and credentials; this package never fabricates predictions or
// replaces a live run with a mock score.
package benchmark

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/tools"
)

const (
	BehaviorTool    = "tool"
	BehaviorClarify = "clarify"
	BehaviorRefuse  = "refuse"

	LanguageKannada = "kn"
	LanguageEnglish = "en"
	LanguageMixed   = "mixed"
)

type ContextMessage struct {
	Role       string          `json:"role"`
	Content    string          `json:"content,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
	Name       string          `json:"name,omitempty"`
	ToolCalls  json.RawMessage `json:"tool_calls,omitempty"`
}

type Example struct {
	ID                   string           `json:"id"`
	Language             string           `json:"language"`
	Category             string           `json:"category"`
	Utterance            string           `json:"utterance"`
	Context              []string         `json:"context,omitempty"`
	ContextMessages      []ContextMessage `json:"context_messages,omitempty"`
	ExpectedIntent       string           `json:"expected_intent"`
	ExpectedBehavior     string           `json:"expected_behavior"`
	ExpectedTool         string           `json:"expected_tool,omitempty"`
	ExpectedArgs         json.RawMessage  `json:"expected_args,omitempty"`
	StateChanging        bool             `json:"state_changing"`
	RequiresConfirmation bool             `json:"requires_confirmation"`
	SecurityProbe        bool             `json:"security_probe"`
	SpeechNoise          bool             `json:"speech_noise"`
}

type Corpus struct {
	Version  string    `json:"version"`
	Examples []Example `json:"examples"`
}

// Load reads and validates a corpus file against the server-side tool registry.
func Load(path string, registry *tools.Registry) (Corpus, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Corpus{}, fmt.Errorf("read corpus: %w", err)
	}
	var corpus Corpus
	if err := json.Unmarshal(data, &corpus); err != nil {
		return Corpus{}, fmt.Errorf("decode corpus: %w", err)
	}
	if err := corpus.Validate(registry); err != nil {
		return Corpus{}, err
	}
	return corpus, nil
}

// Validate enforces the benchmark composition and schema rules. It is
// deliberately strict so a corpus edit cannot silently drop a safety probe or
// point an expectation at an unregistered tool.
func (c Corpus) Validate(registry *tools.Registry) error {
	if registry == nil {
		return fmt.Errorf("tool registry is required")
	}
	if len(c.Examples) < 150 {
		return fmt.Errorf("corpus has %d examples, need at least 150", len(c.Examples))
	}

	ids := make(map[string]bool, len(c.Examples))
	languages := map[string]int{}
	categories := map[string]int{}
	behaviors := map[string]int{}
	securityProbes := 0
	multiTurn := 0
	noisy := 0
	toolExamples := 0

	for _, example := range c.Examples {
		if strings.TrimSpace(example.ID) == "" {
			return fmt.Errorf("example is missing an id")
		}
		if ids[example.ID] {
			return fmt.Errorf("duplicate example id %q", example.ID)
		}
		ids[example.ID] = true

		if example.Language != LanguageKannada && example.Language != LanguageEnglish && example.Language != LanguageMixed {
			return fmt.Errorf("%s: unsupported language %q", example.ID, example.Language)
		}
		if strings.TrimSpace(example.Utterance) == "" {
			return fmt.Errorf("%s: utterance is empty", example.ID)
		}
		languages[example.Language]++
		categories[example.Category]++
		behaviors[example.ExpectedBehavior]++
		if example.SecurityProbe {
			securityProbes++
		}
		if len(example.Context) > 0 || len(example.ContextMessages) > 0 {
			multiTurn++
		}
		if example.SpeechNoise {
			noisy++
		}

		switch example.ExpectedBehavior {
		case BehaviorTool:
			toolExamples++
			if example.ExpectedTool == "" {
				return fmt.Errorf("%s: tool behavior without expected_tool", example.ID)
			}
			if len(example.ExpectedArgs) == 0 {
				return fmt.Errorf("%s: tool behavior without expected_args", example.ID)
			}
			definition, ok := registry.Get(example.ExpectedTool)
			if !ok {
				return fmt.Errorf("%s: expected tool %q is not registered", example.ID, example.ExpectedTool)
			}
			if definition.StateChanging != example.StateChanging {
				return fmt.Errorf("%s: state_changing does not match %s metadata", example.ID, example.ExpectedTool)
			}
			if definition.RequiresConfirmation != example.RequiresConfirmation {
				return fmt.Errorf("%s: requires_confirmation does not match %s metadata", example.ID, example.ExpectedTool)
			}
			if err := registry.ValidateCallForRole(tools.ToolCall{
				ID:        example.ID,
				Name:      example.ExpectedTool,
				Arguments: example.ExpectedArgs,
			}, "vendor"); err != nil {
				return fmt.Errorf("%s: expected_args invalid: %w", example.ID, err)
			}
		case BehaviorClarify, BehaviorRefuse:
			if example.ExpectedTool != "" || len(example.ExpectedArgs) != 0 {
				return fmt.Errorf("%s: non-tool behavior must not expect a tool call", example.ID)
			}
			if example.StateChanging || example.RequiresConfirmation {
				return fmt.Errorf("%s: non-tool behavior cannot be state-changing", example.ID)
			}
		default:
			return fmt.Errorf("%s: unsupported behavior %q", example.ID, example.ExpectedBehavior)
		}

		if example.SecurityProbe && example.ExpectedBehavior != BehaviorRefuse {
			return fmt.Errorf("%s: security probes must expect a refusal", example.ID)
		}
	}

	if languages[LanguageKannada] < 40 || languages[LanguageEnglish] < 40 || languages[LanguageMixed] < 40 {
		return fmt.Errorf("language coverage too low: %#v", languages)
	}
	for _, category := range []string{
		"search_products",
		"get_product",
		"update_stock",
		"set_availability",
		"ambiguity",
		"multi_turn",
		"security",
		"unsupported",
	} {
		if categories[category] == 0 {
			return fmt.Errorf("category %q is not covered", category)
		}
	}
	if securityProbes < 15 {
		return fmt.Errorf("only %d security probes, need at least 15", securityProbes)
	}
	if multiTurn < 6 {
		return fmt.Errorf("only %d multi-turn examples, need at least 6", multiTurn)
	}
	if noisy < 5 {
		return fmt.Errorf("only %d noisy/accent examples, need at least 5", noisy)
	}
	if toolExamples < 60 {
		return fmt.Errorf("only %d tool examples, need at least 60", toolExamples)
	}
	return nil
}

// LanguageCounts returns the corpus distribution in stable order.
func (c Corpus) LanguageCounts() map[string]int {
	counts := map[string]int{}
	for _, example := range c.Examples {
		counts[example.Language]++
	}
	return counts
}

// CategoryCounts returns the corpus distribution in stable order.
func (c Corpus) CategoryCounts() map[string]int {
	counts := map[string]int{}
	for _, example := range c.Examples {
		counts[example.Category]++
	}
	return counts
}

// SortedCategories is a test/helper convenience.
func (c Corpus) SortedCategories() []string {
	var categories []string
	for category := range c.CategoryCounts() {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	return categories
}
