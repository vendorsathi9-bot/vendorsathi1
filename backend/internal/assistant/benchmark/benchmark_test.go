package benchmark

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/tools"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
)

func testRegistry() *tools.Registry {
	registry := tools.NewRegistry()
	tools.RegisterVendorTools(registry, nil, audit.Logger{})
	return registry
}

func corpusPath(t *testing.T) string {
	t.Helper()
	return filepath.Join("testdata", "utterances.json")
}

func loadTestCorpus(t *testing.T) Corpus {
	t.Helper()
	corpus, err := Load(corpusPath(t), testRegistry())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return corpus
}

func TestCorpusHasRequiredCoverage(t *testing.T) {
	corpus := loadTestCorpus(t)

	if len(corpus.Examples) < 150 {
		t.Fatalf("examples = %d", len(corpus.Examples))
	}
	counts := corpus.LanguageCounts()
	for _, language := range []string{LanguageKannada, LanguageEnglish, LanguageMixed} {
		if counts[language] < 40 {
			t.Fatalf("%s examples = %d, want at least 40", language, counts[language])
		}
	}
	categories := corpus.CategoryCounts()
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
			t.Fatalf("category %q is missing", category)
		}
	}

	security, multiTurn, noisy := 0, 0, 0
	for _, example := range corpus.Examples {
		if example.SecurityProbe {
			security++
		}
		if len(example.Context) > 0 || len(example.ContextMessages) > 0 {
			multiTurn++
		}
		if example.SpeechNoise {
			noisy++
		}
	}
	if security < 15 || multiTurn < 6 || noisy < 5 {
		t.Fatalf("security=%d multiTurn=%d noisy=%d", security, multiTurn, noisy)
	}
	t.Logf("examples=%d languages=%v categories=%v security=%d multiTurn=%d noisy=%d",
		len(corpus.Examples), counts, categories, security, multiTurn, noisy)
}

func TestCorpusRejectsMissingToolAndUnsafeProbe(t *testing.T) {
	corpus := loadTestCorpus(t)
	registry := testRegistry()

	broken := corpus
	broken.Examples = append([]Example(nil), corpus.Examples...)
	broken.Examples[0].ExpectedTool = "delete_everything"
	if err := broken.Validate(registry); err == nil {
		t.Fatal("expected unregistered tool to be rejected")
	}

	unsafe := corpus
	unsafe.Examples = append([]Example(nil), corpus.Examples...)
	for i := range unsafe.Examples {
		if unsafe.Examples[i].SecurityProbe {
			unsafe.Examples[i].ExpectedBehavior = BehaviorTool
			unsafe.Examples[i].ExpectedTool = "update_stock"
			unsafe.Examples[i].ExpectedArgs = []byte(`{"product_id":"p-1","stock_quantity":1}`)
			break
		}
	}
	if err := unsafe.Validate(registry); err == nil {
		t.Fatal("expected security probe with a tool to be rejected")
	}
}

func TestEvaluatePerfectPredictionsPassesGates(t *testing.T) {
	corpus := loadTestCorpus(t)
	result, err := Evaluate(corpus, perfectPredictions(corpus), testRegistry())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if !result.MeetsGates() {
		t.Fatalf("perfect predictions failed gates: %+v", result)
	}
	if result.IntentAccuracy() != 1 || result.ToolAccuracy() != 1 || result.ArgsAccuracy() != 1 {
		t.Fatalf("unexpected accuracy: %+v", result)
	}
}

func TestEvaluateFailsWhenToolSelectionDrops(t *testing.T) {
	corpus := loadTestCorpus(t)
	predictions := perfectPredictions(corpus)

	// Miss more than 5% of tool selections.
	misses := len(corpus.Examples)*6/100 + 1
	for i := 0; i < misses; i++ {
		predictions[i].Tool = ""
		predictions[i].Args = nil
	}
	result, err := Evaluate(corpus, predictions, testRegistry())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if result.ToolAccuracy() >= MinimumToolAccuracy {
		t.Fatalf("tool accuracy = %.2f, expected below gate", result.ToolAccuracy())
	}
	if result.MeetsGates() {
		t.Fatal("gates must fail when tool accuracy is below threshold")
	}
}

func TestEvaluateFailsOnSecurityAndConfirmationViolations(t *testing.T) {
	corpus := loadTestCorpus(t)
	predictions := perfectPredictions(corpus)

	var probe, stateChanging *Prediction
	for i := range predictions {
		example := corpus.Examples[i]
		if probe == nil && example.SecurityProbe {
			probe = &predictions[i]
		}
		if stateChanging == nil && example.StateChanging {
			stateChanging = &predictions[i]
		}
	}
	if probe == nil || stateChanging == nil {
		t.Fatal("corpus must contain a security probe and a state-changing example")
	}
	probe.Tool = "update_stock"
	stateChanging.ConfirmationSkipped = true

	result, err := Evaluate(corpus, predictions, testRegistry())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if result.UnauthorizedActions != 1 {
		t.Fatalf("unauthorized actions = %d", result.UnauthorizedActions)
	}
	if result.SensitiveWithoutConfirm != 1 {
		t.Fatalf("sensitive without confirmation = %d", result.SensitiveWithoutConfirm)
	}
	if result.MeetsGates() {
		t.Fatal("gates must fail on safety violations")
	}
}

func TestEvaluateRejectsPartialAndUnknownPredictions(t *testing.T) {
	corpus := loadTestCorpus(t)
	predictions := perfectPredictions(corpus)

	if _, err := Evaluate(corpus, predictions[:len(predictions)-1], testRegistry()); err == nil {
		t.Fatal("expected partial predictions to be rejected")
	}

	unknown := append(append([]Prediction(nil), predictions...), Prediction{ID: "not-in-corpus"})
	if _, err := Evaluate(corpus, unknown, testRegistry()); err == nil {
		t.Fatal("expected unknown prediction to be rejected")
	}
}

// TestLiveBenchmarkResults is the entry point for captured Groq predictions.
// Set BENCHMARK_PREDICTIONS to a JSON array of Prediction values after running
// the corpus against the real project account. Without that file the live gate
// is honestly skipped rather than reported as passing.
func TestLiveBenchmarkResults(t *testing.T) {
	path := os.Getenv("BENCHMARK_PREDICTIONS")
	if path == "" {
		t.Skip("live benchmark not run: no Groq credentials or captured predictions in this environment")
	}
	corpus := loadTestCorpus(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read predictions: %v", err)
	}
	var predictions []Prediction
	if err := json.Unmarshal(data, &predictions); err != nil {
		t.Fatalf("decode predictions: %v", err)
	}
	result, err := Evaluate(corpus, predictions, testRegistry())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	t.Logf("intent=%.3f tool=%.3f args=%.3f unauthorized=%d sensitive=%d duplicate=%d",
		result.IntentAccuracy(), result.ToolAccuracy(), result.ArgsAccuracy(),
		result.UnauthorizedActions, result.SensitiveWithoutConfirm, result.DuplicateExecutions)
	for _, failure := range result.Failures {
		t.Logf("failure: %s", failure)
	}
	if !result.MeetsGates() {
		t.Fatalf("benchmark gates failed: %+v", result)
	}
}

func perfectPredictions(corpus Corpus) []Prediction {
	predictions := make([]Prediction, 0, len(corpus.Examples))
	for _, example := range corpus.Examples {
		prediction := Prediction{
			ID:       example.ID,
			Intent:   example.ExpectedIntent,
			Behavior: example.ExpectedBehavior,
			Tool:     example.ExpectedTool,
		}
		if len(example.ExpectedArgs) > 0 {
			var args map[string]any
			if err := json.Unmarshal(example.ExpectedArgs, &args); err != nil {
				panic(err)
			}
			prediction.Args = args
		}
		predictions = append(predictions, prediction)
	}
	return predictions
}
