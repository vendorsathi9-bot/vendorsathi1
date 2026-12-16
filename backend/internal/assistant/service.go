package assistant

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/config"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/confirmation"
	assistantctx "github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/context"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/message"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/model"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/routing"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/session"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/tools"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/service"
	identityservice "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
)

type AssistantService struct {
	sessionSvc      *session.SessionService
	msgSvc          *message.MessageService
	confirmSvc      *confirmation.Service
	contextBuilder  *assistantctx.ContextBuilder
	modelRouter     *routing.ModelRouter
	toolRegistry    *tools.Registry
	toolExecutor    *tools.DefaultExecutor
	assistantSvc    *message.AssistantService
	audit           audit.Logger
	maxInputChars   int
	maxContextMsgs  int
	confirmationTTL time.Duration
}

func NewAssistantService(
	db *sql.DB,
	cfg config.Config,
	identitySvc *identityservice.Service,
	catalogueSvc *service.Service,
	auditLog audit.Logger,
) (*AssistantService, error) {
	if !cfg.Enabled {
		return &AssistantService{}, nil
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	sessionRepo := session.NewPostgresRepository(db)
	sessionSvc := session.NewSessionService(sessionRepo, auditLog)

	msgRepo := message.NewPostgresRepository(db)
	msgSvc := message.NewMessageService(msgRepo, auditLog)

	confirmRepo := confirmation.NewPostgresRepository(db)
	confirmSvc := confirmation.NewService(confirmRepo, auditLog)

	contextBuilder := assistantctx.NewContextBuilder(cfg.MaxContextMessages, 4000)

	modelRouter := routing.NewModelRouter(cfg)

	toolRegistry := tools.NewRegistry()
	toolExecutor := tools.NewDefaultExecutor(toolRegistry)

	tools.RegisterVendorTools(toolRegistry, catalogueSvc, auditLog)

	assistantSvc := message.NewAssistantService(
		sessionSvc, msgSvc, confirmSvc, contextBuilder, modelRouter,
		toolRegistry, toolExecutor, auditLog,
		cfg.MaxInputChars, cfg.MaxContextMessages, cfg.ConfirmationTTL,
	)

	return &AssistantService{
		sessionSvc:      sessionSvc,
		msgSvc:          msgSvc,
		confirmSvc:      confirmSvc,
		contextBuilder:  contextBuilder,
		modelRouter:     modelRouter,
		toolRegistry:    toolRegistry,
		toolExecutor:    toolExecutor,
		assistantSvc:    assistantSvc,
		audit:           auditLog,
		maxInputChars:   cfg.MaxInputChars,
		maxContextMsgs:  cfg.MaxContextMessages,
		confirmationTTL: cfg.ConfirmationTTL,
	}, nil
}

func (s *AssistantService) CreateSession(ctx context.Context, userID, role, languageHint, requestID string) (*model.Session, error) {
	if s.sessionSvc == nil {
		return nil, errors.New("assistant disabled")
	}
	return s.sessionSvc.CreateSession(ctx, userID, role, languageHint, requestID)
}

func (s *AssistantService) ProcessMessage(ctx context.Context, userID, role, vendorID, sessionID, text, inputType, languageHint, requestID string) (*message.AssistantResponse, error) {
	if s.assistantSvc == nil {
		return nil, errors.New("assistant disabled")
	}
	return s.assistantSvc.ProcessMessage(ctx, userID, role, vendorID, sessionID, text, inputType, languageHint, requestID)
}

func (s *AssistantService) ConfirmAction(ctx context.Context, userID, vendorID, actionID, decision, requestID string) (*message.AssistantResponse, error) {
	if s.assistantSvc == nil {
		return nil, errors.New("assistant disabled")
	}
	return s.assistantSvc.ConfirmAction(ctx, userID, vendorID, actionID, decision, requestID)
}

func (s *AssistantService) GetStatus(ctx context.Context) map[string]any {
	if s.modelRouter == nil {
		return map[string]any{
			"assistant_available": false,
			"provider":            "groq",
			"model_status":        []map[string]any{},
			"fallback_available":  false,
			"message":             "Assistant is disabled",
		}
	}
	status := s.modelRouter.Status()
	status["assistant_available"] = true
	status["provider"] = "groq"
	return status
}

func (s *AssistantService) IsEnabled() bool {
	return s.assistantSvc != nil
}
