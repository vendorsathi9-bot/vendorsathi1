package handlers

import (
	"database/sql"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/storageurls"
	"net/http"
	"strings"
	"time"
)

type adminProduct struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Vendor     string     `json:"vendor"`
	Category   string     `json:"category"`
	PricePaise int64      `json:"price_paise"`
	Stock      int        `json:"stock"`
	Available  bool       `json:"available"`
	ImageURL   *string    `json:"image_url,omitempty"`
	RemovedAt  *time.Time `json:"removed_at"`
}

func (h *AdminHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	limit, offset := adminPage(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 100 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Search is too long", nil, false)
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT p.id::text,p.name,v.business_name,c.name,(p.base_price*100)::bigint,p.stock_quantity,p.manual_availability,p.image_key,p.soft_deleted_at FROM products p JOIN vendors v ON v.id=p.vendor_id JOIN categories c ON c.id=p.category_id WHERE ($1='' OR p.name ILIKE '%' || $1 || '%' OR v.business_name ILIKE '%' || $1 || '%') ORDER BY p.created_at DESC,p.id DESC LIMIT $2 OFFSET $3`, q, limit+1, offset)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer rows.Close()
	items := []adminProduct{}
	var resolver *storageurls.Resolver
	if h.ProductImageResolver != nil { resolver = h.ProductImageResolver }
	for rows.Next() {
		var x adminProduct
		var removed sql.NullTime
		var imageKey sql.NullString
		if err = rows.Scan(&x.ID, &x.Name, &x.Vendor, &x.Category, &x.PricePaise, &x.Stock, &x.Available, &imageKey, &removed); err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
		if imageKey.Valid && resolver != nil {
			if u := resolver.PublicProductImageURL(imageKey.String); u != "" { x.ImageURL = &u }
		}
		if removed.Valid {
			x.RemovedAt = &removed.Time
		}
		items = append(items, x)
	}
	if err = rows.Err(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	more := len(items) > limit
	if more {
		items = items[:limit]
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"products": items, "has_more": more})
}
func (h *AdminHandler) RemoveProduct(w http.ResponseWriter, r *http.Request) {
	actor, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &input); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request", nil, false)
		return
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if !adminUUID.MatchString(r.PathValue("id")) {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid product id", nil, false)
		return
	}
	if len(input.Reason) < 5 || len(input.Reason) > 1000 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "A reason is required", nil, false)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer tx.Rollback()
	var name string
	var removed sql.NullTime
	err = tx.QueryRowContext(r.Context(), `SELECT name,soft_deleted_at FROM products WHERE id=$1 FOR UPDATE`, r.PathValue("id")).Scan(&name, &removed)
	if err == sql.ErrNoRows {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "Product not found", nil, false)
		return
	}
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if removed.Valid {
		response.Error(w, r, http.StatusConflict, "ALREADY_REMOVED", "Product is already removed", nil, false)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE products SET soft_deleted_at=NOW(),manual_availability=FALSE,updated_at=NOW() WHERE id=$1`, r.PathValue("id")); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO audit_logs(actor_user_id,actor_type,action,entity_type,entity_id,before_data,after_data,reason,request_id) VALUES($1,'admin','product.removed','product',$2,jsonb_build_object('name',$3::text,'removed',false),jsonb_build_object('name',$3::text,'removed',true),$4,$5)`, actor.ID, r.PathValue("id"), name, input.Reason, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = tx.Commit(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"removed": true})
}
