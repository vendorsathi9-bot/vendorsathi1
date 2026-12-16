package handlers

import (
	"database/sql"
	"net/http"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/storageurls"
)

type AdminHandler struct {
	Svc                 *service.Service
	DB                  *sql.DB
	ProductImageResolver *storageurls.Resolver
}

func (h *AdminHandler) Overview(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Authentication required."))
		return
	}
	_ = user
	counts, total, sessions, err := h.Svc.AdminOverview(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{
		"users_by_role": map[string]int{
			"customer":       counts[domain.RoleCustomer],
			"vendor":         counts[domain.RoleVendor],
			"delivery_agent": counts[domain.RoleDeliveryAgent],
			"super_admin":    counts[domain.RoleSuperAdmin],
		},
		"total_users":     total,
		"active_sessions": sessions,
	})
}
