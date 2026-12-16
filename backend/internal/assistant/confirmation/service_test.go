package confirmation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/model"
)

type fakeRepo struct {
	actions    map[string]*model.PendingAction
	expiredHit int
	updateErr  error
}

func newFakeRepo(actions ...*model.PendingAction) *fakeRepo {
	repo := &fakeRepo{actions: map[string]*model.PendingAction{}}
	for _, action := range actions {
		repo.actions[action.ID] = action
	}
	return repo
}

func (r *fakeRepo) Create(_ context.Context, p *model.PendingAction) error {
	r.actions[p.ID] = p
	return nil
}

func (r *fakeRepo) GetByID(_ context.Context, id string) (*model.PendingAction, error) {
	action, ok := r.actions[id]
	if !ok {
		return nil, ErrPendingActionNotFound
	}
	copy := *action
	return &copy, nil
}

func (r *fakeRepo) GetBySession(_ context.Context, sessionID string) ([]model.PendingAction, error) {
	var out []model.PendingAction
	for _, action := range r.actions {
		if action.SessionID == sessionID {
			out = append(out, *action)
		}
	}
	return out, nil
}

func (r *fakeRepo) Update(_ context.Context, p *model.PendingAction) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	copy := *p
	r.actions[p.ID] = &copy
	return nil
}

func (r *fakeRepo) MarkExpired(_ context.Context, before time.Time) (int, error) {
	r.expiredHit++
	for _, action := range r.actions {
		if action.Status == model.PendingActionPending && action.ExpiresAt.Before(before) {
			action.Status = model.PendingActionExpired
		}
	}
	return r.expiredHit, nil
}

type noopAudit struct{}

func (noopAudit) Log(context.Context, *string, string, string, string, *string, any, any, string, string) error {
	return nil
}

func pendingAction(id, userID string, expiresAt time.Time) *model.PendingAction {
	return &model.PendingAction{
		ID:        id,
		UserID:    userID,
		SessionID: "as_1",
		ToolName:  "update_stock",
		Status:    model.PendingActionPending,
		ExpiresAt: expiresAt,
	}
}

func TestGetPendingActionEnforcesOwnership(t *testing.T) {
	repo := newFakeRepo(pendingAction("pa_1", "user-a", time.Now().Add(time.Minute)))
	svc := NewService(repo, noopAudit{})

	if _, err := svc.GetPendingAction(context.Background(), "user-b", "pa_1", "req"); !errors.Is(err, ErrPendingActionForbidden) {
		t.Fatalf("expected forbidden error, got %v", err)
	}
	if _, err := svc.GetPendingAction(context.Background(), "user-a", "missing", "req"); !errors.Is(err, ErrPendingActionNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
	if _, err := svc.GetPendingAction(context.Background(), "user-a", "pa_1", "req"); err != nil {
		t.Fatalf("owner should read action, got %v", err)
	}
}

func TestConfirmActionRejectsAnotherOwner(t *testing.T) {
	repo := newFakeRepo(pendingAction("pa_1", "user-a", time.Now().Add(time.Minute)))
	svc := NewService(repo, noopAudit{})

	if _, err := svc.ConfirmAction(context.Background(), "user-b", "pa_1", "req"); !errors.Is(err, ErrPendingActionForbidden) {
		t.Fatalf("expected forbidden error, got %v", err)
	}
	if repo.actions["pa_1"].Status != model.PendingActionPending {
		t.Fatalf("another user must not change action status, got %q", repo.actions["pa_1"].Status)
	}
}

func TestConfirmActionRejectsExpiredActionAndMarksIt(t *testing.T) {
	repo := newFakeRepo(pendingAction("pa_1", "user-a", time.Now().Add(-time.Minute)))
	svc := NewService(repo, noopAudit{})

	if _, err := svc.ConfirmAction(context.Background(), "user-a", "pa_1", "req"); !errors.Is(err, ErrPendingActionExpired) {
		t.Fatalf("expected expired error, got %v", err)
	}
	if repo.actions["pa_1"].Status != model.PendingActionExpired {
		t.Fatalf("expired action status = %q", repo.actions["pa_1"].Status)
	}
}

func TestConfirmActionRejectsAlreadyProcessedAction(t *testing.T) {
	for _, status := range []string{model.PendingActionExecuted, model.PendingActionRejected, model.PendingActionConfirmed} {
		t.Run(status, func(t *testing.T) {
			action := pendingAction("pa_1", "user-a", time.Now().Add(time.Minute))
			action.Status = status
			repo := newFakeRepo(action)
			svc := NewService(repo, noopAudit{})

			_, err := svc.ConfirmAction(context.Background(), "user-a", "pa_1", "req")
			if err == nil {
				t.Fatal("expected an error for a processed action")
			}
			if status == model.PendingActionExecuted && !errors.Is(err, ErrPendingActionAlreadyProcessed) {
				t.Fatalf("expected already processed error, got %v", err)
			}
			if repo.actions["pa_1"].Status != status {
				t.Fatalf("status changed from %q to %q", status, repo.actions["pa_1"].Status)
			}
		})
	}
}

func TestConfirmActionSucceedsForPendingOwner(t *testing.T) {
	repo := newFakeRepo(pendingAction("pa_1", "user-a", time.Now().Add(time.Minute)))
	svc := NewService(repo, noopAudit{})

	action, err := svc.ConfirmAction(context.Background(), "user-a", "pa_1", "req")
	if err != nil {
		t.Fatalf("ConfirmAction: %v", err)
	}
	if action.Status != model.PendingActionConfirmed {
		t.Fatalf("status = %q", action.Status)
	}
	if action.ConfirmedAt == nil {
		t.Fatal("confirmed_at must be set")
	}
	if repo.actions["pa_1"].Status != model.PendingActionConfirmed {
		t.Fatalf("persisted status = %q", repo.actions["pa_1"].Status)
	}
}

func TestRejectActionEnforcesOwnershipAndPendingStatus(t *testing.T) {
	repo := newFakeRepo(pendingAction("pa_1", "user-a", time.Now().Add(time.Minute)))
	svc := NewService(repo, noopAudit{})

	if _, err := svc.RejectAction(context.Background(), "user-b", "pa_1", "req"); !errors.Is(err, ErrPendingActionForbidden) {
		t.Fatalf("expected forbidden error, got %v", err)
	}
	action, err := svc.RejectAction(context.Background(), "user-a", "pa_1", "req")
	if err != nil {
		t.Fatalf("RejectAction: %v", err)
	}
	if action.Status != model.PendingActionRejected || action.CompletedAt == nil {
		t.Fatalf("rejected action = %+v", action)
	}
	if _, err := svc.RejectAction(context.Background(), "user-a", "pa_1", "req"); err == nil {
		t.Fatal("rejecting a processed action must fail")
	}
}

func TestMarkExecutedAndFailedPersistTerminalState(t *testing.T) {
	repo := newFakeRepo(
		pendingAction("pa_exec", "user-a", time.Now().Add(time.Minute)),
		pendingAction("pa_fail", "user-a", time.Now().Add(time.Minute)),
	)
	svc := NewService(repo, noopAudit{})

	if err := svc.MarkExecuted(context.Background(), "pa_exec"); err != nil {
		t.Fatalf("MarkExecuted: %v", err)
	}
	if repo.actions["pa_exec"].Status != model.PendingActionExecuted || repo.actions["pa_exec"].CompletedAt == nil {
		t.Fatalf("executed action = %+v", repo.actions["pa_exec"])
	}
	if err := svc.MarkFailed(context.Background(), "pa_fail"); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}
	if repo.actions["pa_fail"].Status != model.PendingActionFailed || repo.actions["pa_fail"].CompletedAt == nil {
		t.Fatalf("failed action = %+v", repo.actions["pa_fail"])
	}
}

func TestCleanupExpiredDelegatesToRepository(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, noopAudit{})
	if _, err := svc.CleanupExpired(context.Background()); err != nil {
		t.Fatalf("CleanupExpired: %v", err)
	}
	if repo.expiredHit != 1 {
		t.Fatalf("MarkExpired calls = %d", repo.expiredHit)
	}
}
