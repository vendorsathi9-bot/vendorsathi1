package message

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/confirmation"
	assistantctx "github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/context"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/model"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/provider/groq"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/routing"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/session"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/tools"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
)

type AssistantService struct {
	sessionSvc      *session.SessionService
	msgSvc          *MessageService
	confirmSvc      *confirmation.Service
	contextBuilder  *assistantctx.ContextBuilder
	modelRouter     *routing.ModelRouter
	toolRegistry    *tools.Registry
	toolExecutor    *tools.DefaultExecutor
	audit           audit.Logger
	maxInputChars   int
	maxContextMsgs  int
	confirmationTTL time.Duration
}

func NewAssistantService(
	sessionSvc *session.SessionService,
	msgSvc *MessageService,
	confirmSvc *confirmation.Service,
	contextBuilder *assistantctx.ContextBuilder,
	modelRouter *routing.ModelRouter,
	toolRegistry *tools.Registry,
	toolExecutor *tools.DefaultExecutor,
	audit audit.Logger,
	maxInputChars, maxContextMsgs int,
	confirmationTTL time.Duration,
) *AssistantService {
	return &AssistantService{
		sessionSvc:      sessionSvc,
		msgSvc:          msgSvc,
		confirmSvc:      confirmSvc,
		contextBuilder:  contextBuilder,
		modelRouter:     modelRouter,
		toolRegistry:    toolRegistry,
		toolExecutor:    toolExecutor,
		audit:           audit,
		maxInputChars:   maxInputChars,
		maxContextMsgs:  maxContextMsgs,
		confirmationTTL: confirmationTTL,
	}
}

type AssistantResponse struct {
	MessageID     string                    `json:"message_id"`
	Status        string                    `json:"status"`
	Response      *AssistantResponseContent `json:"response,omitempty"`
	Data          interface{}               `json:"data,omitempty"`
	PendingAction *PendingActionInfo        `json:"pending_action,omitempty"`
}

type AssistantResponseContent struct {
	Text     string `json:"text"`
	Language string `json:"language,omitempty"`
}

type PendingActionInfo struct {
	ID        string `json:"id"`
	Summary   string `json:"summary"`
	ExpiresAt string `json:"expires_at"`
}

func (s *AssistantService) ProcessMessage(ctx context.Context, userID, role, vendorID, sessionID, text, inputType, languageHint, requestID string) (*AssistantResponse, error) {
	if len(text) > s.maxInputChars {
		return nil, fmt.Errorf("message too long: max %d characters", s.maxInputChars)
	}

	sess, err := s.sessionSvc.GetSession(ctx, userID, sessionID, requestID)
	if err != nil {
		return nil, err
	}

	// Persist language hint when provided (best-effort) so follow-ups use the right language.
	if languageHint != "" && sess.LanguageHint != languageHint {
		sess.LanguageHint = languageHint
	}

	_, err = s.msgSvc.CreateUserMessage(ctx, sessionID, userID, text, inputType, languageHint, requestID)
	if err != nil {
		return nil, err
	}

	return s.runAssistantLoop(ctx, userID, role, vendorID, sessionID, sess, requestID, 0)
}

func (s *AssistantService) runAssistantLoop(ctx context.Context, userID, role, vendorID, sessionID string, sess *model.Session, requestID string, depth int) (*AssistantResponse, error) {
	const maxSteps = 4
	if depth >= maxSteps {
		return &AssistantResponse{Status: "completed", Response: &AssistantResponseContent{Text: "I need a bit more detail to finish that safely.", Language: sess.LanguageHint}}, nil
	}

	history, err := s.msgSvc.GetHistory(ctx, sessionID, userID, s.maxContextMsgs, "")
	if err != nil {
		return nil, err
	}

	ctxBuilder, err := s.contextBuilder.Build(ctx, sessionID, userID, sess.LanguageHint, history)
	if err != nil {
		return nil, err
	}

	groqMessages := ctxBuilder.ToGroqMessages()
	groqTools := s.toolRegistry.ToGroqTools(role)

	req := routing.ModelRequest{
		Model:       s.modelRouter.PrimaryModel,
		Messages:    s.toGroqMessages(groqMessages),
		Tools:       s.toGroqTools(groqTools),
		ToolChoice:  "auto",
		Temperature: 0.1,
		MaxTokens:   1024,
	}

	resp, err := s.modelRouter.Generate(ctx, req)
	if err != nil {
		return s.handleModelError(ctx, userID, sessionID, requestID, err)
	}

	assistantMsg := &model.Message{
		ID:          newMessageID(),
		SessionID:   sessionID,
		UserID:      userID,
		MessageRole: "assistant",
		InputType:   "text",
		Content:     resp.Message.Content,
		Language:    sess.LanguageHint,
	}

	if len(resp.Message.ToolCalls) > 0 {
		return s.handleToolCalls(ctx, userID, role, vendorID, sessionID, sess, assistantMsg, resp.Message.ToolCalls, requestID, depth)
	}

	_, err = s.msgSvc.CreateAssistantMessage(ctx, sessionID, userID, resp.Message.Content, sess.LanguageHint, requestID)
	if err != nil {
		return nil, err
	}

	_ = s.sessionSvc.UpdateActivity(ctx, sessionID)

	return &AssistantResponse{
		MessageID: assistantMsg.ID,
		Status:    "completed",
		Response: &AssistantResponseContent{
			Text:     resp.Message.Content,
			Language: sess.LanguageHint,
		},
	}, nil
}

func (s *AssistantService) handleToolCalls(ctx context.Context, userID, role, vendorID, sessionID string, sess *model.Session, assistantMsg *model.Message, toolCalls []groq.ToolCall, requestID string, depth int) (*AssistantResponse, error) {
	// Persist assistant tool-call message(s) for replayable context.
	if len(toolCalls) > 0 {
		// store one assistant message per tool call to keep tool_call_id linkage simple.
		for i, tc := range toolCalls {
			m := &model.Message{
				ID:            newMessageID(),
				SessionID:     sessionID,
				UserID:        userID,
				MessageRole:   "assistant",
				InputType:     "tool",
				Content:       "",
				Language:      sess.LanguageHint,
				ToolName:      tc.Function.Name,
				ToolCallID:    tc.ID,
				ToolArguments: tc.Function.Arguments,
			}
			if i == 0 {
				assistantMsg = m
			}
			if err := s.msgSvc.CreateMessage(ctx, m, requestID); err != nil {
				return nil, err
			}
		}
	}

	executedAnyReadOnly := false
	for _, tc := range toolCalls {
		def, ok := s.toolRegistry.Get(tc.Function.Name)
		if !ok {
			content := fmt.Sprintf("Tool %s not available", tc.Function.Name)
			_ = s.msgSvc.CreateMessage(ctx, &model.Message{ID: newMessageID(), SessionID: sessionID, UserID: userID, MessageRole: "tool", InputType: "tool", ToolName: tc.Function.Name, ToolCallID: tc.ID, ToolResult: `{"error":"tool_not_found"}`}, requestID)
			_, _ = s.msgSvc.CreateAssistantMessage(ctx, sessionID, userID, content, sess.LanguageHint, requestID)
			return &AssistantResponse{MessageID: assistantMsg.ID, Status: "completed", Response: &AssistantResponseContent{Text: content, Language: sess.LanguageHint}}, nil
		}

		call := tools.ToolCall{ID: tc.ID, Name: tc.Function.Name, Arguments: json.RawMessage(tc.Function.Arguments)}
		if err := s.toolRegistry.ValidateCallForRole(call, role); err != nil {
			content := fmt.Sprintf("Action not allowed: %s", err.Error())
			_ = s.msgSvc.CreateMessage(ctx, &model.Message{ID: newMessageID(), SessionID: sessionID, UserID: userID, MessageRole: "tool", InputType: "tool", ToolName: tc.Function.Name, ToolCallID: tc.ID, ToolArguments: tc.Function.Arguments, ToolResult: fmt.Sprintf(`{"error":%q}`, err.Error())}, requestID)
			_, _ = s.msgSvc.CreateAssistantMessage(ctx, sessionID, userID, content, sess.LanguageHint, requestID)
			return &AssistantResponse{MessageID: assistantMsg.ID, Status: "completed", Response: &AssistantResponseContent{Text: content, Language: sess.LanguageHint}}, nil
		}

		if def.RequiresConfirmation {
			idempotencyKey := fmt.Sprintf("confirm-%s-%s", sessionID, tc.ID)
			summary := fmt.Sprintf("Execute %s: %s", def.Name, s.summarizeArgs(def, tc.Function.Arguments))
			pending, err := s.confirmSvc.CreatePendingAction(ctx, userID, sessionID, def.Name,
				json.RawMessage(tc.Function.Arguments), summary, idempotencyKey, s.confirmationTTL, requestID)
			if err != nil {
				return nil, err
			}
			// Store a tool message recording that confirmation is required (no execution).
			_ = s.msgSvc.CreateMessage(ctx, &model.Message{ID: newMessageID(), SessionID: sessionID, UserID: userID, MessageRole: "tool", InputType: "tool", ToolName: def.Name, ToolCallID: tc.ID, ToolArguments: tc.Function.Arguments, ToolResult: fmt.Sprintf(`{"status":"awaiting_confirmation","pending_action_id":%q}`, pending.ID)}, requestID)
			_, _ = s.msgSvc.CreateAssistantMessage(ctx, sessionID, userID, summary, sess.LanguageHint, requestID)
			return &AssistantResponse{
				MessageID:     assistantMsg.ID,
				Status:        "awaiting_confirmation",
				Response:      &AssistantResponseContent{Text: summary, Language: sess.LanguageHint},
				PendingAction: &PendingActionInfo{ID: pending.ID, Summary: pending.HumanSummary, ExpiresAt: pending.ExpiresAt.Format(time.RFC3339)},
			}, nil
		}

		principal := tools.Principal{UserID: userID, Role: role, VendorID: vendorID, SessionID: sessionID}
		result, err := s.toolExecutor.Execute(ctx, principal, call)
		toolResult := ""
		if err != nil {
			toolResult = fmt.Sprintf(`{"error":%q}`, err.Error())
		} else {
			b, mErr := json.Marshal(result.Result)
			if mErr != nil {
				toolResult = fmt.Sprintf(`{"result":%q}`, fmt.Sprintf("%v", result.Result))
			} else {
				toolResult = string(b)
			}
		}
		_ = s.msgSvc.CreateMessage(ctx, &model.Message{ID: newMessageID(), SessionID: sessionID, UserID: userID, MessageRole: "tool", InputType: "tool", ToolName: def.Name, ToolCallID: tc.ID, ToolArguments: tc.Function.Arguments, ToolResult: toolResult}, requestID)
		if err != nil {
			content := fmt.Sprintf("Action failed: %s", err.Error())
			_, _ = s.msgSvc.CreateAssistantMessage(ctx, sessionID, userID, content, sess.LanguageHint, requestID)
			return &AssistantResponse{MessageID: assistantMsg.ID, Status: "completed", Response: &AssistantResponseContent{Text: content, Language: sess.LanguageHint}}, nil
		}
		executedAnyReadOnly = true
		// continue to next tool call (bounded by model output); state-changing calls already returned above.
	}
	if executedAnyReadOnly {
		return s.runAssistantLoop(ctx, userID, role, vendorID, sessionID, sess, requestID, depth+1)
	}

	return &AssistantResponse{MessageID: assistantMsg.ID, Status: "completed", Response: &AssistantResponseContent{Text: "No action taken"}}, nil
}

func (s *AssistantService) ConfirmAction(ctx context.Context, userID, vendorID, actionID, decision, requestID string) (*AssistantResponse, error) {
	pending, err := s.confirmSvc.GetPendingAction(ctx, userID, actionID, requestID)
	if err != nil {
		return nil, err
	}

	if decision == "reject" {
		_, err := s.confirmSvc.RejectAction(ctx, userID, actionID, requestID)
		if err != nil {
			return nil, err
		}
		return &AssistantResponse{
			Status:   "completed",
			Response: &AssistantResponseContent{Text: "Action cancelled."},
		}, nil
	}

	def, ok := s.toolRegistry.Get(pending.ToolName)
	if !ok {
		return nil, fmt.Errorf("tool not found: %s", pending.ToolName)
	}

	args := json.RawMessage(pending.ValidatedArguments)
	call := tools.ToolCall{
		ID:        tools.NewToolID(),
		Name:      def.Name,
		Arguments: args,
	}
	if err := s.toolRegistry.ValidateCallForRole(call, "vendor"); err != nil {
		return nil, err
	}

	_, err = s.confirmSvc.ConfirmAction(ctx, userID, actionID, requestID)
	if err != nil {
		return nil, err
	}

	principal := tools.Principal{
		UserID:    userID,
		Role:      "vendor",
		VendorID:  vendorID,
		SessionID: pending.SessionID,
	}

	// Record an assistant tool-call + tool-result transcript for replay.
	toolCallID := call.ID
	_ = s.msgSvc.CreateMessage(ctx, &model.Message{ID: newMessageID(), SessionID: pending.SessionID, UserID: userID, MessageRole: "assistant", InputType: "tool", ToolName: def.Name, ToolCallID: toolCallID, ToolArguments: string(args)}, requestID)

	result, err := s.toolExecutor.Execute(ctx, principal, call)
	toolResult := ""
	if err != nil {
		toolResult = fmt.Sprintf(`{"error":%q}`, err.Error())
		_ = s.msgSvc.CreateMessage(ctx, &model.Message{ID: newMessageID(), SessionID: pending.SessionID, UserID: userID, MessageRole: "tool", InputType: "tool", ToolName: def.Name, ToolCallID: toolCallID, ToolArguments: string(args), ToolResult: toolResult}, requestID)
		_ = s.confirmSvc.MarkFailed(ctx, actionID)
		msg := fmt.Sprintf("Action failed: %s", err.Error())
		_, _ = s.msgSvc.CreateAssistantMessage(ctx, pending.SessionID, userID, msg, "", requestID)
		return &AssistantResponse{Status: "completed", Response: &AssistantResponseContent{Text: msg}}, nil
	}
	b, mErr := json.Marshal(result.Result)
	if mErr != nil {
		toolResult = fmt.Sprintf(`{"result":%q}`, fmt.Sprintf("%v", result.Result))
	} else {
		toolResult = string(b)
	}
	_ = s.msgSvc.CreateMessage(ctx, &model.Message{ID: newMessageID(), SessionID: pending.SessionID, UserID: userID, MessageRole: "tool", InputType: "tool", ToolName: def.Name, ToolCallID: toolCallID, ToolArguments: string(args), ToolResult: toolResult}, requestID)
	_ = s.confirmSvc.MarkExecuted(ctx, actionID)

	return &AssistantResponse{
		Status:   "completed",
		Response: &AssistantResponseContent{Text: fmt.Sprintf("Confirmed. Done: %v", result.Result)},
		Data:     result.Result,
	}, nil
}

func (s *AssistantService) handleModelError(ctx context.Context, userID, sessionID, requestID string, err error) (*AssistantResponse, error) {
	return &AssistantResponse{
		Status: "unavailable",
		Response: &AssistantResponseContent{
			Text: "The assistant is currently unavailable. Please try again later.",
		},
	}, nil
}

func (s *AssistantService) summarizeArgs(def *tools.ToolDefinition, args string) string {
	return fmt.Sprintf("%s(%s)", def.Name, args)
}

func (s *AssistantService) toGroqMessages(msgs []map[string]any) []routing.Message {
	var result []routing.Message
	for _, m := range msgs {
		msg := routing.Message{
			Role:    fmt.Sprint(m["role"]),
			Content: fmt.Sprint(m["content"]),
		}
		if v, ok := m["tool_call_id"]; ok {
			msg.ToolCallID = fmt.Sprint(v)
		}
		if v, ok := m["name"]; ok {
			msg.Name = fmt.Sprint(v)
		}
		if tc, ok := m["tool_calls"]; ok {
			switch calls := tc.(type) {
			case []routing.ToolCall:
				msg.ToolCalls = calls
			case []map[string]any:
				for _, c := range calls {
					fn, _ := c["function"].(map[string]any)
					msg.ToolCalls = append(msg.ToolCalls, routing.ToolCall{
						ID:       fmt.Sprint(c["id"]),
						Type:     fmt.Sprint(c["type"]),
						Function: routing.Function{Name: fmt.Sprint(fn["name"]), Arguments: fmt.Sprint(fn["arguments"])},
					})
				}
			case []any:
				for _, raw := range calls {
					c, _ := raw.(map[string]any)
					fn, _ := c["function"].(map[string]any)
					msg.ToolCalls = append(msg.ToolCalls, routing.ToolCall{
						ID:       fmt.Sprint(c["id"]),
						Type:     fmt.Sprint(c["type"]),
						Function: routing.Function{Name: fmt.Sprint(fn["name"]), Arguments: fmt.Sprint(fn["arguments"])},
					})
				}
			}
		}
		result = append(result, msg)
	}
	return result
}

func (s *AssistantService) toGroqTools(tools []map[string]any) []groq.Tool {
	var result []groq.Tool
	for _, t := range tools {
		result = append(result, groq.Tool{
			Type: t["type"].(string),
			Function: groq.FunctionDef{
				Name:        t["function"].(map[string]any)["name"].(string),
				Description: t["function"].(map[string]any)["description"].(string),
				Parameters:  t["function"].(map[string]any)["parameters"],
			},
		})
	}
	return result
}
