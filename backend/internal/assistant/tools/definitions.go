package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/service"
)

func RegisterVendorTools(r *Registry, catSvc *service.Service, auditLog audit.Logger) {
	// Read-only tools
	r.Register(&ToolDefinition{
		Name:                 "search_vendor_products",
		Description:          "Search the authenticated vendor's own catalogue by product name/category text. Use this when the user asks to find/show/list/look up products, or when you must resolve a product name to a product_id before another action.",
		RoleAllowlist:        []string{"vendor"},
		StateChanging:        false,
		RequiresConfirmation: false,
		InputSchema:          json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","minLength":1,"maxLength":120},"limit":{"type":"integer","minimum":1,"maximum":50,"default":20}},"required":["query"]}`),
		Execute: func(ctx context.Context, principal Principal, args json.RawMessage) (any, error) {
			var p struct {
				Query string `json:"query"`
				Limit int    `json:"limit"`
			}
			if err := json.Unmarshal(args, &p); err != nil {
				return nil, err
			}
			if p.Limit <= 0 || p.Limit > 50 {
				p.Limit = 20
			}
			products, err := catSvc.ListVendorProducts(ctx, principal.UserID)
			if err != nil {
				return nil, err
			}
			var result []map[string]any
			for _, prod := range products {
				if p.Query != "" && !strings.Contains(strings.ToLower(prod.Name), strings.ToLower(p.Query)) {
					continue
				}
				result = append(result, map[string]any{
					"id": prod.ID, "name": prod.Name, "category_id": prod.CategoryID,
					"base_price": prod.BasePrice, "stock": prod.StockQuantity,
					"available": prod.ManualAvailability,
				})
				if len(result) >= p.Limit {
					break
				}
			}
			return map[string]any{"products": result}, nil
		},
	})

	r.Register(&ToolDefinition{
		Name:                 "get_vendor_product",
		Description:          "Get details for one vendor product by exact product_id. Use only when product_id is known (from user or prior tool result).",
		RoleAllowlist:        []string{"vendor"},
		StateChanging:        false,
		RequiresConfirmation: false,
		InputSchema:          json.RawMessage(`{"type":"object","properties":{"product_id":{"type":"string","minLength":1}},"required":["product_id"]}`),
		Execute: func(ctx context.Context, principal Principal, args json.RawMessage) (any, error) {
			var p struct {
				ProductID string `json:"product_id"`
			}
			if err := json.Unmarshal(args, &p); err != nil {
				return nil, err
			}
			prod, err := catSvc.FindVendorProduct(ctx, principal.UserID, p.ProductID)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"id": prod.ID, "name": prod.Name, "category_id": prod.CategoryID,
				"description": prod.Description, "base_price": prod.BasePrice,
				"stock": prod.StockQuantity, "available": prod.ManualAvailability,
			}, nil
		},
	})

	// State-changing tools with confirmation
	r.Register(&ToolDefinition{
		Name:                 "update_stock",
		Description:          "Update stock quantity for a vendor product. State-changing: requires explicit confirmation before execution. Requires clear product_id and stock_quantity; never guess.",
		RoleAllowlist:        []string{"vendor"},
		StateChanging:        true,
		RequiresConfirmation: true,
		InputSchema:          json.RawMessage(`{"type":"object","properties":{"product_id":{"type":"string","minLength":1},"stock_quantity":{"type":"integer","minimum":0}},"required":["product_id","stock_quantity"]}`),
		Execute: func(ctx context.Context, principal Principal, args json.RawMessage) (any, error) {
			var p struct {
				ProductID     string `json:"product_id"`
				StockQuantity int    `json:"stock_quantity"`
			}
			if err := json.Unmarshal(args, &p); err != nil {
				return nil, err
			}
			if _, err := catSvc.SetProductStock(ctx, principal.UserID, p.ProductID, p.StockQuantity, "assistant"); err != nil {
				return nil, err
			}
			_ = auditLog.Log(ctx, &principal.UserID, "vendor", "assistant.stock.update", "product", &p.ProductID, nil, map[string]any{"stock": p.StockQuantity}, "", "assistant")
			return map[string]any{"product_id": p.ProductID, "stock": p.StockQuantity}, nil
		},
	})

	r.Register(&ToolDefinition{
		Name:                 "set_product_availability",
		Description:          "Set a vendor product available/unavailable. State-changing: requires explicit confirmation before execution. Requires clear product_id and available boolean; never guess.",
		RoleAllowlist:        []string{"vendor"},
		StateChanging:        true,
		RequiresConfirmation: true,
		InputSchema:          json.RawMessage(`{"type":"object","properties":{"product_id":{"type":"string","minLength":1},"available":{"type":"boolean"}},"required":["product_id","available"]}`),
		Execute: func(ctx context.Context, principal Principal, args json.RawMessage) (any, error) {
			var p struct {
				ProductID string `json:"product_id"`
				Available bool   `json:"available"`
			}
			if err := json.Unmarshal(args, &p); err != nil {
				return nil, err
			}
			if _, err := catSvc.SetProductAvailability(ctx, principal.UserID, p.ProductID, p.Available, "assistant"); err != nil {
				return nil, err
			}
			_ = auditLog.Log(ctx, &principal.UserID, "vendor", "assistant.availability.update", "product", &p.ProductID, nil, map[string]any{"available": p.Available}, "", "assistant")
			return map[string]any{"product_id": p.ProductID, "available": p.Available}, nil
		},
	})
}

func NewToolID() string {
	return fmt.Sprintf("tc_%d", time.Now().UnixNano())
}
