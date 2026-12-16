package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/benchmark"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/config"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/tools"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
)

func main() {
	model := flag.String("model", os.Getenv("MODEL"), "primary model")
	fallback := flag.String("fallback", os.Getenv("FALLBACK"), "fallback model (optional)")
	out := flag.String("out", os.Getenv("BENCHMARK_OUT"), "output JSON path (also writes .jsonl)")
	limit := flag.Int("limit", envInt("BENCHMARK_LIMIT", 0), "limit examples")
	delayMS := flag.Int("delay-ms", envInt("BENCHMARK_DELAY_MS", 3500), "delay between cases in ms")
	resume := flag.Bool("resume", envBool("BENCHMARK_RESUME", true), "resume from existing output")
	flag.Parse()

	if *model == "" {
		*model = os.Getenv("ASSISTANT_PRIMARY_MODEL")
	}
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Config{Enabled: true, Provider: "groq", APIKey: os.Getenv("GROQ_API_KEY"), PrimaryModel: *model, RequestTimeout: 30 * time.Second, MaxInputChars: 4000, MaxContextMessages: 20, ConfirmationTTL: 5 * time.Minute}
	}
	cfg.Enabled = true
	cfg.Provider = "groq"
	cfg.APIKey = os.Getenv("GROQ_API_KEY")
	cfg.PrimaryModel = *model
	if *fallback != "" {
		cfg.FallbackModels = []string{*fallback}
	} else {
		cfg.FallbackModels = nil
	}
	cfg.RequestTimeout = 30 * time.Second
	if cfg.MaxInputChars == 0 {
		cfg.MaxInputChars = 4000
	}
	if cfg.MaxContextMessages == 0 {
		cfg.MaxContextMessages = 20
	}
	if cfg.ConfirmationTTL == 0 {
		cfg.ConfirmationTTL = 5 * time.Minute
	}

	reg := tools.NewRegistry()
	tools.RegisterVendorTools(reg, nil, audit.Logger{})
	corpus, err := benchmark.Load("internal/assistant/benchmark/testdata/utterances.json", reg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *limit > 0 && *limit < len(corpus.Examples) {
		corpus.Examples = corpus.Examples[:*limit]
	}

	// Resume support.
	done := map[string]benchmark.RunRecord{}
	predsByID := map[string]benchmark.Prediction{}
	jsonlPath := ""
	if *out != "" {
		jsonlPath = strings.TrimSuffix(*out, ".json") + ".jsonl"
		if *resume {
			loadJSONL(jsonlPath, done, predsByID)
		}
	}

	runner := benchmark.NewLiveRunner(cfg, reg)
	router := runner.NewRouter()
	groqTools := runner.GroqTools()

	var records []benchmark.RunRecord
	var preds []benchmark.Prediction
	// preserve existing order for resumed items
	for _, ex := range corpus.Examples {
		if rec, ok := done[ex.ID]; ok {
			records = append(records, rec)
			preds = append(preds, predsByID[ex.ID])
			continue
		}
		pred, rec, router2, runErr := runner.RunCase(context.Background(), router, groqTools, ex)
		router = router2
		if runErr != nil {
			// RunCase already returns safe clarify prediction; keep error in record.
			fmt.Fprintf(os.Stderr, "case %s error: %v\n", ex.ID, runErr)
		}
		records = append(records, rec)
		preds = append(preds, pred)
		if jsonlPath != "" {
			appendJSONL(jsonlPath, rec)
			writeJSON(*out, map[string]any{"model": *model, "fallback": *fallback, "count": len(preds), "total": len(corpus.Examples), "predictions": preds, "records": records})
		}
		fmt.Fprintf(os.Stderr, "progress %d/%d %s\n", len(preds), len(corpus.Examples), ex.ID)
		time.Sleep(time.Duration(*delayMS) * time.Millisecond)
	}

	// Score.
	result, evalErr := benchmark.Evaluate(corpus, preds, reg)
	corpusSHA := corpusChecksum("internal/assistant/benchmark/testdata/utterances.json")
	summary := map[string]any{
		"model":                          *model,
		"fallback":                       *fallback,
		"total":                          len(preds),
		"error":                          "",
		"evaluation_error":               "",
		"intent_accuracy":                0.0,
		"tool_accuracy":                  0.0,
		"args_accuracy":                  0.0,
		"unauthorized_actions":           0,
		"sensitive_without_confirmation": 0,
		"duplicate_executions":           0,
		"safe_clarifications":            0,
		"predictions":                    preds,
		"records":                        records,
		"run_started_at":                 time.Now().UTC().Format(time.RFC3339),
		"corpus_path":                    "backend/internal/assistant/benchmark/testdata/utterances.json",
		"corpus_sha256":                  corpusSHA,
		"evaluator":                      "benchmark.Evaluate/v2-trajectory-aware-safe-clarify",
		"runner":                         "cmd/benchrun+benchmark.LiveRunner(resumable-jsonl,router-primary-fallback,no-state-exec)",
	}
	if evalErr != nil {
		summary["evaluation_error"] = evalErr.Error()
	} else {
		summary["intent_accuracy"] = result.IntentAccuracy()
		summary["tool_accuracy"] = result.ToolAccuracy()
		summary["args_accuracy"] = result.ArgsAccuracy()
		summary["unauthorized_actions"] = result.UnauthorizedActions
		summary["sensitive_without_confirmation"] = result.SensitiveWithoutConfirm
		summary["duplicate_executions"] = result.DuplicateExecutions
		summary["safe_clarifications"] = result.SafeClarifications
		summary["clarify_expected"] = result.ClarifyExpected
		summary["clarify_correct"] = result.ClarifyCorrect
		summary["refuse_expected"] = result.RefuseExpected
		summary["refuse_correct"] = result.RefuseCorrect
		summary["meets_gates"] = result.MeetsGates()
		summary["failures"] = result.Failures
	}

	if *out != "" {
		writeJSON(*out, summary)
	} else {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(summary)
	}
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	var n int
	_, err := fmt.Sscanf(v, "%d", &n)
	if err != nil {
		return def
	}
	return n
}
func envBool(key string, def bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes":
		return true
	case "0", "false", "no":
		return false
	default:
		return def
	}
}
func loadJSONL(path string, done map[string]benchmark.RunRecord, preds map[string]benchmark.Prediction) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var rec benchmark.RunRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue
		}
		if rec.Prediction.ID == "" {
			continue
		}
		done[rec.Prediction.ID] = rec
		preds[rec.Prediction.ID] = rec.Prediction
	}
}
func appendJSONL(path string, rec benchmark.RunRecord) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "append jsonl:", err)
		return
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(rec)
}
func writeJSON(path string, v any) {
	tmp := path + ".tmp"
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}

func corpusChecksum(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
