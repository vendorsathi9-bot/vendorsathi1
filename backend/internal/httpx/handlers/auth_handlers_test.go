package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/handlers"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/router"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/repository"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
)

type memoryRepo struct {
	mu            sync.Mutex
	users         map[string]domain.User
	byEmail       map[string]string
	pw            map[string]string
	sessions      map[string]domain.Session
	sessionByHash map[string]string
	tokens        map[string]domain.EmailActionToken
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{users: map[string]domain.User{}, byEmail: map[string]string{}, pw: map[string]string{}, sessions: map[string]domain.Session{}, sessionByHash: map[string]string{}, tokens: map[string]domain.EmailActionToken{}}
}
func (m *memoryRepo) CreateUserWithPassword(_ context.Context, user domain.User, passwordHash, refreshTokenHash string, refreshExpiresAt time.Time) (domain.User, domain.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	email := normalizeEmail(user.Email)
	if _, ok := m.byEmail[email]; ok {
		return domain.User{}, domain.Session{}, repository.ErrConflict
	}
	id := newID("usr")
	now := time.Now().UTC()
	u := domain.User{ID: id, Name: user.Name, Email: email, PasswordHash: passwordHash, Status: domain.StatusActive, PreferredLanguage: "en", Roles: []string{domain.RoleCustomer}, CreatedAt: now, UpdatedAt: now}
	m.users[id] = u
	m.byEmail[email] = id
	m.pw[id] = passwordHash
	sid := newID("ses")
	sess := domain.Session{ID: sid, UserID: id, RefreshTokenHash: refreshTokenHash, ExpiresAt: refreshExpiresAt, CreatedAt: now}
	m.sessions[sid] = sess
	m.sessionByHash[refreshTokenHash] = sid
	return u, sess, nil
}
func (m *memoryRepo) FindUserByEmail(_ context.Context, email string) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.byEmail[normalizeEmail(email)]
	if !ok {
		return domain.User{}, repository.ErrNotFound
	}
	u := m.users[id]
	u.PasswordHash = m.pw[id]
	return u, nil
}
func (m *memoryRepo) FindUserByID(_ context.Context, id string) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return domain.User{}, repository.ErrNotFound
	}
	u.PasswordHash = m.pw[id]
	return u, nil
}
func (m *memoryRepo) FindPasswordHashByEmail(ctx context.Context, email string) (domain.User, string, error) {
	u, err := m.FindUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, "", err
	}
	return u, u.PasswordHash, nil
}
func (m *memoryRepo) CreateSession(_ context.Context, userID, refreshTokenHash string, expiresAt time.Time) (domain.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sid := newID("ses")
	s := domain.Session{ID: sid, UserID: userID, RefreshTokenHash: refreshTokenHash, ExpiresAt: expiresAt, CreatedAt: time.Now().UTC()}
	m.sessions[sid] = s
	m.sessionByHash[refreshTokenHash] = sid
	return s, nil
}
func (m *memoryRepo) FindActiveSessionByHash(_ context.Context, refreshTokenHash string) (domain.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sid, ok := m.sessionByHash[refreshTokenHash]
	if !ok {
		return domain.Session{}, repository.ErrNotFound
	}
	s := m.sessions[sid]
	if s.RevokedAt != nil {
		return s, repository.ErrSessionRevoked
	}
	if time.Now().After(s.ExpiresAt) {
		return s, repository.ErrNotFound
	}
	return s, nil
}
func (m *memoryRepo) RotateSession(_ context.Context, _ string, oldHash, newHash string, newExpiresAt time.Time) (domain.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sid, ok := m.sessionByHash[oldHash]
	if !ok {
		return domain.Session{}, repository.ErrNotFound
	}
	s := m.sessions[sid]
	if s.RevokedAt != nil || time.Now().After(s.ExpiresAt) {
		if s.RevokedAt != nil {
			for id, ss := range m.sessions {
				if ss.UserID == s.UserID && ss.RevokedAt == nil {
					now := time.Now().UTC()
					ss.RevokedAt = &now
					m.sessions[id] = ss
				}
			}
			return domain.Session{}, repository.ErrSessionRevoked
		}
		return domain.Session{}, repository.ErrNotFound
	}
	now := time.Now().UTC()
	s.RevokedAt = &now
	m.sessions[sid] = s
	ns := domain.Session{ID: newID("ses"), UserID: s.UserID, RefreshTokenHash: newHash, ExpiresAt: newExpiresAt, CreatedAt: now}
	m.sessions[ns.ID] = ns
	m.sessionByHash[newHash] = ns.ID
	return ns, nil
}
func (m *memoryRepo) RevokeSessionByHash(_ context.Context, refreshTokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	sid, ok := m.sessionByHash[refreshTokenHash]
	if !ok {
		return nil
	}
	s := m.sessions[sid]
	if s.RevokedAt == nil {
		now := time.Now().UTC()
		s.RevokedAt = &now
		m.sessions[sid] = s
	}
	return nil
}
func (m *memoryRepo) RevokeSessionFamilyByHash(_ context.Context, refreshTokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	sid, ok := m.sessionByHash[refreshTokenHash]
	if !ok {
		return nil
	}
	uid := m.sessions[sid].UserID
	for id, s := range m.sessions {
		if s.UserID == uid && s.RevokedAt == nil {
			now := time.Now().UTC()
			s.RevokedAt = &now
			m.sessions[id] = s
		}
	}
	return nil
}
func (m *memoryRepo) CreateEmailActionToken(_ context.Context, userID, purpose, tokenHash string, expiresAt time.Time) (domain.EmailActionToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := domain.EmailActionToken{ID: newID("tok"), UserID: userID, Purpose: purpose, TokenHash: tokenHash, ExpiresAt: expiresAt, CreatedAt: time.Now().UTC()}
	m.tokens[tokenHash] = t
	return t, nil
}
func (m *memoryRepo) ConsumeEmailActionToken(_ context.Context, purpose, tokenHash string, now time.Time) (domain.EmailActionToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tokens[tokenHash]
	if !ok || t.Purpose != purpose || t.ConsumedAt != nil || now.After(t.ExpiresAt) {
		return domain.EmailActionToken{}, repository.ErrNotFound
	}
	t.ConsumedAt = &now
	m.tokens[tokenHash] = t
	return t, nil
}
func (m *memoryRepo) MarkEmailVerified(_ context.Context, userID string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return repository.ErrNotFound
	}
	u.EmailVerified = true
	u.UpdatedAt = at
	m.users[userID] = u
	return nil
}
func (m *memoryRepo) UpdatePasswordHash(_ context.Context, userID, passwordHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return repository.ErrNotFound
	}
	u.PasswordHash = passwordHash
	m.pw[userID] = passwordHash
	m.users[userID] = u
	return nil
}
func (m *memoryRepo) EnsureSuperAdmin(_ context.Context, name, email, passwordHash string, now time.Time) (domain.User, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	email = normalizeEmail(email)
	if id, ok := m.byEmail[email]; ok {
		u := m.users[id]
		if !contains(u.Roles, domain.RoleSuperAdmin) {
			u.Roles = append(u.Roles, domain.RoleSuperAdmin)
			sort.Strings(u.Roles)
		}
		u.EmailVerified = true
		m.users[id] = u
		return u, false, nil
	}
	id := newID("usr")
	u := domain.User{ID: id, Name: name, Email: email, PasswordHash: passwordHash, EmailVerified: true, Status: domain.StatusActive, PreferredLanguage: "en", Roles: []string{domain.RoleSuperAdmin}, CreatedAt: now, UpdatedAt: now}
	m.users[id] = u
	m.byEmail[email] = id
	m.pw[id] = passwordHash
	return u, true, nil
}
func (m *memoryRepo) GetAdminOverview(_ context.Context) (map[string]int, int, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	counts := map[string]int{domain.RoleCustomer: 0, domain.RoleVendor: 0, domain.RoleDeliveryAgent: 0, domain.RoleSuperAdmin: 0}
	for _, u := range m.users {
		for _, r := range u.Roles {
			counts[r]++
		}
	}
	active := 0
	for _, s := range m.sessions {
		if s.RevokedAt == nil && time.Now().Before(s.ExpiresAt) {
			active++
		}
	}
	return counts, len(m.users), active, nil
}

var idMu sync.Mutex
var idN int

func newID(p string) string {
	idMu.Lock()
	defer idMu.Unlock()
	idN++
	return p + "-" + strconv.Itoa(idN)
}
func normalizeEmail(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(bytes.TrimSpace(b))
}
func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func setupRouter(repo repository.Repository) http.Handler {
	tm := service.NewTokenManager("12345678901234567890123456789012", 15*time.Minute)
	svc := service.New(repo, tm, audit.Logger{}, 24*time.Hour)
	return router.New(router.Deps{Auth: &handlers.AuthHandler{Svc: svc, AppEnv: "test", RefreshTTL: 24 * time.Hour}, Admin: &handlers.AdminHandler{Svc: svc}, Health: &handlers.HealthHandler{}, AuthMW: middleware.AuthDeps{Tokens: tm, Users: repo}, RateLimit: func(string) bool { return true }})
}

func TestRegisterEndpoint(t *testing.T) {
	repo := newMemoryRepo()
	h := setupRouter(repo)
	body := bytes.NewBufferString(`{"name":"A","email":"a@b.com","password":"strong-password"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	data := resp["data"].(map[string]any)
	if data["verification_required"] != true {
		t.Fatalf("resp: %+v", data)
	}
}

func TestAdminOverviewForbiddenForCustomer(t *testing.T) {
	repo := newMemoryRepo()
	h := setupRouter(repo)
	// register
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(`{"name":"A","email":"a@b.com","password":"strong-password"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	// login
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"a@b.com","password":"strong-password"}`))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login status %d body %s", w.Code, w.Body.String())
	}
	var login map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &login)
	token := login["data"].(map[string]any)["access_token"].(string)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/overview", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}
