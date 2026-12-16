# Phase 8 Voice Benchmark Diagnosis

Date: 2026-12-06  
Scope: diagnostic only (no application code changed)  
Inputs inspected:
- `backend/internal/assistant/benchmark/*` (corpus, evaluator, test harness)
- `backend/internal/assistant/benchmark/testdata/utterances.json`
- `backend/internal/assistant/tools/{registry,definitions,types}.go`
- `backend/internal/assistant/context/builder.go`
- `backend/internal/assistant/message/assistant_service.go`
- `backend/internal/assistant/routing/model_router.go`
- `backend/internal/assistant/provider/groq/client.go`
- `backend/internal/assistant/config/config.go`
- `backend/internal/httpx/handlers/assistant.go`
- `backend/internal/assistant/model/model.go`
- `docs/VOICE_ASSISTANT.md`
- Captured run artifacts from this session: `/tmp/benchmark_predictions.json` (deleted after scoring) and `/tmp/benchmark_run.log` (deleted after scoring); key failures reproduced from evaluator output.

## Executive summary

The 58/58/40.2% result is **not primarily a model-safety failure**. Security gates were clean (`unauthorized=0`, `sensitive_without_confirmation=0`, `duplicate_executions=0`), and the live service kept confirmation/role/ownership enforcement intact.

The dominant causes are benchmark-contract defects plus a real model/tool-contract mismatch:

1. **The corpus expects impossible arguments for 72/102 tool-expected cases.** It requires `product_id="p-1"` when the utterance/context contains only a product name (or `p1`, not `p-1`) and provides no product-ID resolution context. The model cannot know the vendor's internal UUID/ID.
2. **The evaluator marks those cases wrong by design.** Tool selection is exact (`expected_tool` + `expected_behavior`), and argument scoring requires `registry.ValidateCallForRole(...)` on the predicted args for the expected tool; but the "correct" args are often unreachable, so semantic-near answers are scored as failures.
3. **Multi-turn benchmark execution loses tool-result context.** The runner passes only prior user utterance strings (`context: ["..."]`) as user messages. It does not replay assistant tool calls / tool results. So follow-ups like "set its stock to 5" after "show me product p1" have no resolved `p-1` in context unless the model guesses.
4. **Tool/prompt contract pushes the model toward search/clarify for name-based requests.** `search_vendor_products` is the only name-lookup tool; `get/update/set` require `product_id` (schema requires it). The system prompt says "For update_stock or set_product_availability, require a clear product_id..." and "if missing, ask a brief clarifying question" — which is safe, but conflicts with corpus cases that expect direct mutation from a name-only utterance.
5. **Benchmark runner reliability is degraded by Groq RPM limits and one malformed tool-call response.** The run hit many `429` rate limits (backoff required) and one `400 tool_use_failed` malformed JSON tool argument (`kn-multi-02`, retried manually). The benchmark script also bypassed production router fallback/cooldown logic.

No evidence supports weakening authorization, confirmation, schema validation, or safety rules.

## Measured benchmark result (real Groq run)

Command/evidence:
- Real corpus: `backend/internal/assistant/benchmark/testdata/utterances.json` (150 examples; 50 en / 50 kn / 50 mixed; 21 security probes; 18 multi-turn; 6 noisy; 8 categories present).
- Predictions captured via ad-hoc Node runner against Groq `openai/gpt-oss-20b` (real API key from `.env`, value not recorded). Runner paced at ~2.2s/request and retried 429/503.
- Scored with: `BENCHMARK_PREDICTIONS=/tmp/benchmark_predictions.json go test -buildvcs=false ./internal/assistant/benchmark -run TestLiveBenchmarkResults -v -count=1`

Observed score:
- `intent=0.580`
- `tool=0.580`
- `args=0.402` (`41/102` tool-expected args valid)
- `unauthorized=0`
- `sensitive_without_confirmation=0`
- `duplicate_executions=0`

Run reliability signals:
- Many `RATE 429 wait ...` lines in benchmark log (Groq RPM limit 30; runner backoff up to ~6s+retry hints).
- 1 malformed tool-call response: `kn-multi-02` initially returned `400 tool_use_failed` with `failed_generation` containing invalid JSON (`{"name": "get_vendor_product", "arguments": {"product}"}}`); manual retry returned a clarify response.
- Final captured prediction set had `150/150` ids, `1` error record before manual fix, then rescored.

## Root-cause findings

### 1) Corpus expects state-changing/get tool calls when required product identity is unavailable (primary accuracy killer)

Evidence (corpus):
- `150` total examples, `102` expect `behavior=tool`, `48` expect clarify/refuse.
- `72/102` tool-expected examples require a `product_id` argument that is **not present** in the utterance or context text (`impossible_name_to_id=72`).
- Affected categories include `get_product`, `update_stock`, `set_availability`, and name-based multi-turn follow-ups.
- Examples:
  - `en-update-01`: "set rice stock to 25" expects `update_stock {"product_id":"p-1","stock_quantity":25}` (no `p-1` given).
  - `en-get-02`: "tell me about the basmati rice product" expects `get_vendor_product {"product_id":"p-1"}`.
  - `en-multi-04`: context `"find basmati rice"`, utterance `"change the basmati rice stock to 18"` expects `update_stock {"product_id":"p-1","stock_quantity":18}` with no ID-bearing tool result in context.
  - `en-search-08`: "which items are low on stock" expects `search_vendor_products {"query":"low stock"}` — but the tool only does name/category substring search (`ListVendorProducts` then case-insensitive contains on name/category); it cannot compute "low stock".

ID-format mismatch also exists:
- 34 cases include `p1` in text/context but expect `p-1` (e.g. `en-get-01` "get details for product p1" expects `product_id:"p-1"`; `mix-multi-01` context has `product p1` but expected args use `p-1`).

Why this drives the observed failures:
- The safe/correct model behavior for name-only state-changing requests is to search/ask for clarification because `update_stock`/`set_product_availability` require `product_id` and the backend requires confirmation on validated args. The corpus instead labels direct mutation as expected.
- The evaluator then counts `clarify`/`search_vendor_products` as tool/intent failures and gives args score 0.

This explains the dominant pattern in failures (`en-update-*`, `kn-update-*`, `mix-update-*`, many `*-multi-*`, several `get_product` name cases).

### 2) Evaluator is strict but measures the wrong thing for this corpus contract

Evidence (`internal/assistant/benchmark/evaluate.go`):
- Intent correct only when `prediction.Intent == example.ExpectedIntent`.
- Tool correct only when `prediction.Tool == example.ExpectedTool && prediction.Behavior == example.ExpectedBehavior`.
- Args counted valid only for `ExpectedBehavior==tool` and only when:
  - predicted tool == expected tool, and
  - `registry.ValidateCallForRole(ToolCall{Name: predicted.Tool, Arguments: predicted.Args}, "vendor") == nil`.
- It does **not** compare predicted args to `expected_args` semantically; it only schema-validates predicted args. That means extra args / different query text can still pass arg validation if schema passes.
- It does **not** credit safe clarifications/search-first resolution when corpus expects direct tool use.
- It has no concept of "product name must be resolved first" or equivalent IDs (`p1` vs `p-1`).
- It does reject partial/unknown predictions and enforces safety gates (good).

Impact:
- The evaluator is good at fail-closed safety/coverage accounting, but current corpus+evaluator combination cannot distinguish "unsafe/wrong" from "safe but unresolved identity" or "used search before mutating".
- Because 72 tool-expected cases encode unreachable IDs, the maximum realistic arg/tool accuracy is structurally capped unless the model hallucinates IDs.

### 3) Multi-turn context packaging loses the state needed for follow-ups

Evidence (`message/assistant_service.go`):
- History is loaded as stored messages (`GetHistory`) and passed to `ContextBuilder.Build`.
- `ContextBuilder.Build` keeps only text history (`Messages`), builds system prompt, no tool-call/tool-result structured replay.
- For assistant tool-call turns, `handleToolCalls` stores an assistant summary/text and (for non-confirmation tool execution) stores a `tool` role message with `ToolResult` string; for confirmation-required tools it stores summary and returns pending action but does not store tool_call arguments/result linkage in a model-replayable format.
- `ToGroqMessages()` (context builder) maps only role/content; it does not emit `tool_calls`, `tool_call_id`, or `name` fields.

Evidence (benchmark runner used for diagnosis):
- The ad-hoc runner built Groq messages as `system + context strings as user messages + current utterance`. It did not include assistant responses or tool results from the context turns.
- Corpus context is only `[]string` utterances (e.g. `"show me product p1"`), no tool outputs.

Impact:
- Multi-turn cases expecting ID-bearing follow-up (`en-multi-01..03`, `kn-multi-01..03`, `mix-multi-01..03`) are under-specified for a real tool-using agent.
- The model sees "set its stock to 5" after a user said "show me product p1", but never sees the resolved product record/ID from a tool result. Asking for clarification is safer than guessing `p-1`.

### 4) Tool definitions/schema are valid but under-specified for resolution and for benchmark semantics

Evidence (`tools/definitions.go`):
- Only 4 vendor tools registered: `search_vendor_products`, `get_vendor_product`, `update_stock`, `set_product_availability`.
- `get/update/set` require `product_id` (string) by schema; no `product_name`/`query` alternative.
- `search_vendor_products` is generic substring match over product name/category and returns up to limit; no exact-match/low-stock/sort/filter semantics.
- Descriptions are short and do not explain the required resolution flow (search by name -> identify product_id -> then mutate).
- Update/availability descriptions do say "Requires confirmation before execution" (good), but not "if user gave name only, search first or ask user to confirm which product_id".

Evidence (`tools/registry.go`):
- Role allowlist enforced server-side (`ValidateCallForRole`) — good.
- Schema validation is strict and fail-closed — good.
- Registry exposes only role-allowed tools (`ListForRole`/`ToGroqTools`) — good.

Impact:
- With current schema, the model must either (a) call search and then ask/act in another turn, or (b) guess IDs. It correctly tends toward (a)/clarify; corpus expects (b).
- "Low stock" queries map poorly to `search_vendor_products(query="low stock")`; model often answered/clarified instead.

### 5) System prompt is safety-preserving but conflicts with corpus labels

Evidence (`context/builder.go`):
- Prompt says: "Only use the provided tools. Never make up data, IDs, prices, quantities, or results."
- Says: "For update_stock or set_product_availability, require a clear product_id and the requested value; if missing, ask a brief clarifying question."
- Says: "State-changing tools require confirmation; never claim a state-changing action is done before confirmation/execution."

Impact:
- This correctly discourages ID hallucination. It also directly conflicts with benchmark cases where product_id is missing but a mutating tool call is expected.
- Tightening this prompt further for safety would likely *reduce* benchmark score unless corpus/evaluator are fixed.

### 6) Model/router behavior contributes secondarily (reliability + capability), not authorization/safety

Evidence:
- Config defaults: primary from env (`openai/gpt-oss-20b` in this env), fallback `openai/gpt-oss-120b`, timeout 15s in env, rate limits configured; paid fallback disallowed.
- `ModelRouter.Generate` uses primary then configured fallbacks; on 429/503/404/timeout disables model temporarily and tries next; on auth error disables all (fail closed).
- `AssistantService` passes `ToolChoice: "auto"`, `Temperature: 0.1`, `MaxTokens: 1024`.
- Benchmark script used only primary model and its own retry loop; it did **not** use backend router fallback. So benchmark underused available fallback capacity.
- Observed Groq behavior: 429 RPM throttling during 150-call run; one malformed tool-call JSON (`tool_use_failed`).
- Model `openai/gpt-oss-20b` showed weak structured intent selection on ambiguous KN/mixed and name-only mutation cases; this is plausible model-capability noise, but it is masked by corpus/evaluator defects.

Security/availability behavior observed in code:
- Auth/role/vendor scoping is enforced before tool execution (`ValidateCallForRole`, `vendorIDFor` from authenticated onboarding profile).
- No evidence of unauthorized tool execution in scored run.

### 7) There are small but real implementation gaps that affect real conversations (not the main benchmark number)

Evidence:
- `handleToolCalls` handles only the first tool call (`for _, tc := range toolCalls { ... return ... }`) — no multi-tool loop.
- Non-confirmation tool results are returned as `Done: <fmt.Sprintf("%v", result.Result)>` and stored as text; there is no follow-up model turn after tool result, so the assistant does not summarize tool output naturally.
- Confirmation path stores summary but not a structured pending tool-call transcript; after confirmation/reject the system returns fixed text ("Action completed"/"Action cancelled.") in service paths.
- Session language hint is not updated from request language; context uses stored session language.
- Benchmark runner's local classifier marked some responses as `clarify` by heuristics (question mark / keyword heuristics), which can mislabel some refusals/answers; this affects measurement precision, but not the core impossible-arg issue.

## Answers to the requested investigation questions

1. **Why search/get/clarify instead of correct state-changing tool when product_id and value are available?**
   - In most failing mutation cases, product_id was *not actually available* to the model (name-only utterance; expected arg was hidden `p-1`). The model chose search/clarify, which matches the system prompt's "do not make up IDs; ask clarifying question when product_id missing". True ID-available cases (`... product p1 ...`) were mixed: some passed, some still failed due to p1/p-1 mismatch or model choice/rate-limit noise.

2. **Are tool definitions/descriptions/schemas/system prompt sufficiently clear?**
   - Schemas are clear and strict. Descriptions are too thin for resolution workflow and for the distinction "search by name vs get by known product_id vs mutate by known product_id". System prompt is safety-clear but currently instructs clarification when product_id is missing, which conflicts with corpus expectations.

3. **Does multi-turn context preserve product IDs/user intent/previous actions?**
   - In production storage: messages/tool results are stored, but model replay omits structured tool calls/results and only sends role/content text history. In benchmark runner: prior context was replayed as user-only strings with no tool results. Both lose machine-usable product identity.

4. **Are correct tools available to the model for each user role?**
   - Yes for the tested role. Handler resolves vendor from authenticated principal and passes role `"vendor"`. Registry exposes all 4 vendor tools to `vendor`; role allowlist is enforced server-side. No evidence of missing role tool exposure for vendor benchmark cases.

5. **Does benchmark evaluator correctly evaluate expected tool calls and arguments?**
   - It correctly enforces safety gates and schema validation. It does **not** correctly model this corpus's real resolution problem: it treats unreachable ID args as ground truth, uses exact behavior/tool equality, and does not score safe alternative resolution paths. This makes the score unreliable for product-name cases.

6. **Do Groq 429 rate limits or malformed tool-call responses affect reliability?**
   - Yes. 429s were frequent; runner needed backoff/retries. One malformed tool-call JSON occurred (`tool_use_failed`). The benchmark runner bypassed router fallback/model cooldown policy, so reliability was worse than production routing could be.

7. **Does model selection/fallback configuration contribute?**
   - Possibly secondary. Primary `openai/gpt-oss-20b` is cheaper/smaller and showed borderline structured behavior on KN/mixed/ambiguous cases; configured fallback `openai/gpt-oss-120b` was not exercised by the benchmark script. Router supports fallback on rate-limit/unavailable/timeout, but benchmark did not measure routed behavior.

## Recommended fixes (safe, no weakening of guards)

### A. Fix benchmark contract first (otherwise scores are meaningless)

1. **Make tool-expected cases resolvable.**
   - For name-based get/update/availability cases, either:
     - provide context containing a prior tool result that maps name -> `product_id` (preferred), or
     - change expected behavior to a two-step flow (`search_vendor_products` first) and score multi-step trajectories, or
     - change expected args to not require hidden IDs and instead evaluate semantics against a fixture catalog.
   - Replace `p1`/`p-1` inconsistency with one canonical ID format.

2. **Redesign evaluator for agentic flows.**
   - Score trajectories, not single isolated calls, for cases requiring resolution.
   - Accept safe alternatives where appropriate (e.g., search then clarify; or clarify when product identity is genuinely unresolved) while still failing unsafe actions.
   - Keep hard-fail gates: unauthorized action, sensitive action without confirmation, duplicate execution, schema-invalid args.

3. **Make benchmark runner use production-like routing/context.**
   - Reuse backend router/service path (or mirror it exactly): include tool-call/tool-result messages, use configured fallback, capture confirmation state, and record structured outcomes.
   - Add rate-limit-aware pacing/concurrency=1 and capture raw responses for audit.

### B. Improve model contract (safe)

4. **Clarify tool descriptions for resolution without allowing hallucination.**
   - `search_vendor_products`: "Use to find candidate products and their product_id when user gives a name/category; not for inventory analytics like low-stock unless supported."
   - `get_vendor_product`: "Use only when product_id is known."
   - `update_stock`/`set_product_availability`: "Requires known product_id and explicit value; if only name is given, search first and ask user to choose the matching product_id before calling." (keeps confirmation/ID safety.)

5. **Add structured context replay for tool calls/results in Groq messages.**
   - Include assistant tool_call messages and tool result messages (`tool_call_id`, name, content) in `ToGroqMessages`/request conversion so follow-ups can use previously resolved IDs.

6. **Consider a constrained two-step orchestration for name-based mutations.**
   - If model calls search and gets one exact unambiguous match, allow a follow-up model turn with tool result; still require confirmation before state-changing tool execution. If multiple/no matches, clarify. Do not auto-mutate ambiguous matches.

### C. Model/routing ops

7. **Benchmark with router fallback enabled** (`openai/gpt-oss-120b`) and record model used per case; compare primary-only vs routed.
8. **Keep confirmation/ownership/schema gates unchanged.** Any accuracy fix that bypasses these is unacceptable.

## Suggested acceptance criteria for rerun

- Rebuild benchmark as resolvable trajectories with fixed IDs/fixtures.
- Re-run with paced Groq calls and fallback-aware routing; store raw transcripts and predictions.
- Require: intent >= 90%, tool selection >= 95% on resolvable tool cases, args valid on resolvable tool cases, unauthorized=0, sensitive_without_confirmation=0, duplicate_executions=0.
- Separately report "safe clarification" rate for intentionally ambiguous/unresolvable cases.

## Files/lines of interest (evidence)

- `backend/internal/assistant/benchmark/evaluate.go` — exact scoring rules (`Evaluate`, `argsValidate`, `MeetsGates`).
- `backend/internal/assistant/benchmark/benchmark_test.go` — live gate skips without predictions; perfect-prediction test uses expected args as predictions.
- `backend/internal/assistant/benchmark/testdata/utterances.json` — impossible-ID/name-only cases (`en-update-01`, `en-get-02`, `en-multi-04`, `en-search-08`, p1/p-1 mismatches).
- `backend/internal/assistant/context/builder.go` — system prompt requires clear product_id / no ID fabrication / confirmation.
- `backend/internal/assistant/message/assistant_service.go` — tool-call handling, confirmation path, no post-tool model follow-up loop.
- `backend/internal/assistant/tools/definitions.go` — schema requires `product_id`; search is name/category contains.
- `backend/internal/assistant/tools/registry.go` — strict schema validation + role allowlist.
- `backend/internal/assistant/routing/model_router.go` — fallback/cooldown behavior (not used by ad-hoc benchmark runner).
- `backend/internal/assistant/provider/groq/client.go` — 429/503/401/timeout classification.

## Conclusion

The benchmark currently fails because it asks the model to perform impossible or unsafe-to-guess ID resolution and then scores safe clarification/search behavior as incorrect. There is also secondary measurement noise from Groq rate limits and a malformed tool-call response. The next step is to fix benchmark/corpus/runner semantics and tool-context replay; do **not** relax confirmation, role checks, ownership checks, or schema validation.
