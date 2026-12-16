package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	cartdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/domain"
	cartservice "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/service"
	customerdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/domain"
	customerservice "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/service"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	inventorydomain "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/domain"
	inventoryservice "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/service"
	onboardingdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	ordersdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/orders/repository"
	udhaardomain "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/domain"
	udhaarservice "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/service"
)

const (
	vendorResponseTimeout = 10 * time.Minute
	paymentTimeout        = 10 * time.Minute
	orderNumberPrefix     = "VSA"
)

type Service struct {
	Repo          repository.Repository
	CartSvc       *cartservice.Service
	CustomerSvc   *customerservice.Service
	OnboardingSvc *onboardingservice.Service
	InventorySvc  *inventoryservice.Service
	UdhaarSvc     *udhaarservice.Service
	Audit         audit.Logger
}

func New(
	repo repository.Repository,
	cartSvc *cartservice.Service,
	customerSvc *customerservice.Service,
	onboardingSvc *onboardingservice.Service,
	inventorySvc *inventoryservice.Service,
	udhaarSvc *udhaarservice.Service,
	auditLogger audit.Logger,
) *Service {
	return &Service{
		Repo:          repo,
		CartSvc:       cartSvc,
		CustomerSvc:   customerSvc,
		OnboardingSvc: onboardingSvc,
		InventorySvc:  inventorySvc,
		UdhaarSvc:     udhaarSvc,
		Audit:         auditLogger,
	}
}

func (s *Service) CreateOrder(ctx context.Context, customerUserID string, req ordersdomain.OrderCreateRequest, idempotencyKey, requestID string) (*ordersdomain.Order, error) {
	if idempotencyKey != "" {
		if exists, err := s.Repo.CheckOrderIdempotency(ctx, idempotencyKey); err != nil {
			return nil, err
		} else if exists {
			orderID, err := s.Repo.GetOrderIDByIdempotencyKey(ctx, idempotencyKey)
			if err != nil {
				return nil, err
			}
			order, _, err := s.Repo.GetOrder(ctx, orderID)
			return order, err
		}
	}

	// Validate request
	if len(req.Items) == 0 {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Order must have at least one item")
	}
	if req.FulfilmentType != ordersdomain.FulfilmentDelivery && req.FulfilmentType != ordersdomain.FulfilmentPickup {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid fulfilment type")
	}
	if req.PaymentMethod != ordersdomain.PaymentMethodUPI && req.PaymentMethod != ordersdomain.PaymentMethodCash && req.PaymentMethod != ordersdomain.PaymentMethodUdhaar {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid payment method")
	}

	// Validate cart against live catalogue
	cartItems := make([]cartdomain.CartItem, len(req.Items))
	for i, item := range req.Items {
		cartItems[i] = cartdomain.CartItem{
			ProductID: item.ProductID,
			VariantID: item.VariantID,
			Quantity:  item.Quantity,
		}
	}

	cartResp, err := s.CartSvc.ValidateCart(ctx, cartItems)
	if err != nil {
		return nil, err
	}
	if !cartResp.Valid {
		return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("INVALID_CART"), cartResp.Error)
	}

	// Delivery orders need the customer's address pincode. Pickup orders do not.
	customerPincode := ""
	var deliveryAddress *customerdomain.CustomerAddress
	if req.FulfilmentType == ordersdomain.FulfilmentDelivery {
		customerAddr, err := s.CustomerSvc.GetAddress(ctx, customerUserID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("NO_ADDRESS"), "Delivery address required")
			}
			return nil, err
		}
		customerPincode = customerAddr.Pincode
		deliveryAddress = &customerAddr
	}

	quote, err := s.CartSvc.GetQuote(ctx, cartItems, string(req.FulfilmentType), customerPincode)
	if err != nil {
		return nil, err
	}
	if !quote.Valid {
		return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("INVALID_QUOTE"), quote.Error)
	}

	// Validate payment method
	if req.PaymentMethod == ordersdomain.PaymentMethodUdhaar {
		credit, err := s.UdhaarSvc.GetCreditAccount(ctx, cartResp.VendorID, customerUserID)
		if err != nil {
			return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("UDHAAR_NOT_APPROVED"), "Udhaar not approved for this vendor")
		}
		if !credit.Approved {
			return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("UDHAAR_NOT_APPROVED"), "Udhaar not approved for this vendor")
		}
		available := credit.CreditLimit.Paise - credit.OutstandingBalance.Paise
		totalPaise := parseMoneyPaise(quote.Total)
		if available < totalPaise {
			return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("UDHAAR_LIMIT_EXCEEDED"), "Insufficient Udhaar credit limit")
		}
	}

	// Get vendor details for commission snapshot. The cart reports a vendors.id,
	// so resolve by id rather than by owner user id.
	vendorProfile, err := s.OnboardingSvc.GetVendorProfileByID(ctx, cartResp.VendorID)
	if err != nil {
		return nil, err
	}
	if !vendorProfile.CanAcceptNewOrder {
		return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("VENDOR_NOT_ACCEPTING_ORDERS"), "Vendor is not accepting new orders")
	}
	if req.FulfilmentType == ordersdomain.FulfilmentDelivery && !vendorProfile.DeliveryEnabled {
		return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("FULFILMENT_NOT_ENABLED"), "Vendor does not offer delivery")
	}
	if req.FulfilmentType == ordersdomain.FulfilmentPickup && !vendorProfile.PickupEnabled {
		return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("FULFILMENT_NOT_ENABLED"), "Vendor does not offer pickup")
	}

	deliveryFee := parseMoney(quote.DeliveryFee)
	pickupFee := parseMoney(quote.PickupFee)
	subtotal := parseMoney(quote.Subtotal)
	total := parseMoney(quote.Total)

	// Commission snapshot is computed from the quoted subtotal at order time so
	// later rate changes cannot rewrite historical orders.
	basis, rateBasisPoints, err := s.commissionSettings(ctx)
	if err != nil {
		return nil, err
	}
	commissionAmount := ordersdomain.NewMoney(calculateCommission(subtotal.Paise, total.Paise, basis, rateBasisPoints))
	commissionRate := float64(rateBasisPoints) / 10000

	// Generate order number
	orderNumber := s.generateOrderNumber()

	// Create order
	order := &ordersdomain.Order{
		ID:                      newUUID(),
		OrderNumber:             orderNumber,
		CustomerUserID:          customerUserID,
		VendorID:                cartResp.VendorID,
		FulfilmentType:          req.FulfilmentType,
		OrderStatus:             ordersdomain.OrderStatusPlaced,
		PaymentMethod:           req.PaymentMethod,
		PaymentStatus:           s.initialPaymentStatus(req.PaymentMethod),
		Subtotal:                subtotal,
		DeliveryFee:             deliveryFee,
		PickupFee:               pickupFee,
		CommissionBasisSnapshot: basis,
		CommissionRateSnapshot:  commissionRate,
		CommissionAmount:        commissionAmount,
		Total:                   total,
		Currency:                quote.Currency,
		DeliveryDistanceMetres:  quote.DistanceMetres,
		VendorResponseExpiresAt: ptr(time.Now().Add(vendorResponseTimeout)),
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}
	if deliveryAddress != nil {
		order.DeliveryAddressSnapshot, err = json.Marshal(map[string]string{
			"house_building": deliveryAddress.HouseBuilding,
			"street":         deliveryAddress.Street,
			"locality":       deliveryAddress.Locality,
			"city":           deliveryAddress.City,
			"state":          deliveryAddress.State,
			"pincode":        deliveryAddress.Pincode,
		})
		if err != nil {
			return nil, err
		}
	}

	// Create order items
	orderItems := make([]ordersdomain.OrderItem, len(quote.Items))
	for i, item := range quote.Items {
		var variantID, variantLabel *string
		if item.VariantID != "" {
			variantID = &item.VariantID
		}
		if item.VariantLabel != "" {
			variantLabel = &item.VariantLabel
		}
		orderItems[i] = ordersdomain.OrderItem{
			ID:                   newUUID(),
			OrderID:              order.ID,
			ProductID:            item.ProductID,
			VariantID:            variantID,
			ProductNameSnapshot:  item.ProductName,
			VariantLabelSnapshot: variantLabel,
			UnitPriceSnapshot:    parseMoney(item.UnitPrice),
			Quantity:             item.Quantity,
			LineTotal:            parseMoney(item.Subtotal),
			CreatedAt:            time.Now(),
		}
	}

	// Save order
	if err := s.Repo.CreateOrder(ctx, order, orderItems, idempotencyKey); err != nil {
		if errors.Is(err, repository.ErrDuplicateIdempotency) {
			orderID, lookupErr := s.Repo.GetOrderIDByIdempotencyKey(ctx, idempotencyKey)
			if lookupErr != nil {
				return nil, lookupErr
			}
			existing, _, lookupErr := s.Repo.GetOrder(ctx, orderID)
			return existing, lookupErr
		}
		return nil, err
	}

	// Post Udhaar credit if applicable
	if req.PaymentMethod == ordersdomain.PaymentMethodUdhaar {
		idempotencyKey := fmt.Sprintf("udhaar-charge-%s", order.ID)
		if err := s.UdhaarSvc.PostOrderCredit(ctx, cartResp.VendorID, customerUserID, order.ID, toUdhaarMoney(total), idempotencyKey); err != nil {
			_ = s.Repo.UpdateOrderStatus(ctx, order.ID, ordersdomain.OrderStatusCancelled, "system", "system", ptr("Udhaar credit failed"))
			return nil, err
		}
	}

	_ = s.Audit.Log(ctx, &customerUserID, "customer", "order.create", "order", &order.ID, nil,
		map[string]any{
			"order_number":   order.OrderNumber,
			"vendor_id":      order.VendorID,
			"total":          order.Total.String(),
			"payment_method": order.PaymentMethod,
		}, "", requestID)

	return order, nil
}

// Helper to convert ordersdomain.Money to udhaar.Money
func toUdhaarMoney(m ordersdomain.Money) udhaardomain.Money {
	return udhaardomain.NewMoney(m.Paise)
}

func (s *Service) initialPaymentStatus(method ordersdomain.PaymentMethod) ordersdomain.PaymentStatus {
	switch method {
	case ordersdomain.PaymentMethodUPI:
		return ordersdomain.PaymentStatusPending
	case ordersdomain.PaymentMethodCash:
		return ordersdomain.PaymentStatusNotNeeded
	case ordersdomain.PaymentMethodUdhaar:
		return ordersdomain.PaymentStatusPaid
	default:
		return ordersdomain.PaymentStatusPending
	}
}

func (s *Service) UpdateOrderPaymentStatus(ctx context.Context, orderID string, paymentStatus ordersdomain.PaymentStatus) error {
	return s.Repo.UpdateOrderPaymentStatus(ctx, orderID, paymentStatus)
}

// resolveVendorID maps the authenticated vendor owner (users.id) to the
// vendors.id that orders are stored against. Authorization must compare the
// order's vendor_id with this resolved value, never with the user id.
func (s *Service) resolveVendorID(ctx context.Context, vendorUserID string) (string, error) {
	profile, err := s.OnboardingSvc.GetVendorProfile(ctx, vendorUserID)
	if err != nil {
		return "", err
	}
	return profile.ID, nil
}

func IsOrderNotFound(err error) bool {
	return repository.IsOrderNotFound(err)
}

func (s *Service) GetOrder(ctx context.Context, id string) (*ordersdomain.Order, []ordersdomain.OrderItem, error) {
	return s.Repo.GetOrder(ctx, id)
}

func (s *Service) GetOrderByNumber(ctx context.Context, number string) (*ordersdomain.Order, []ordersdomain.OrderItem, error) {
	return s.Repo.GetOrderByNumber(ctx, number)
}

func (s *Service) ListCustomerOrders(ctx context.Context, customerUserID string, limit int, cursor string) ([]ordersdomain.Order, string, error) {
	return s.Repo.ListCustomerOrders(ctx, customerUserID, limit, cursor)
}

func (s *Service) ListVendorOrders(ctx context.Context, vendorUserID string, status *ordersdomain.OrderStatus, limit int, cursor string) ([]ordersdomain.Order, string, error) {
	vendorID, err := s.resolveVendorID(ctx, vendorUserID)
	if err != nil {
		return nil, "", err
	}
	return s.Repo.ListVendorOrders(ctx, vendorID, status, limit, cursor)
}

// GetCustomerOrder returns an order only when it belongs to the authenticated
// customer. Ownership is enforced here, not in the HTTP layer.
func (s *Service) GetCustomerOrder(ctx context.Context, customerUserID, orderID string) (*ordersdomain.Order, []ordersdomain.OrderItem, error) {
	order, items, err := s.Repo.GetOrder(ctx, orderID)
	if err != nil {
		if repository.IsOrderNotFound(err) {
			return nil, nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Order not found")
		}
		return nil, nil, err
	}
	if order.CustomerUserID != customerUserID {
		return nil, nil, httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this customer")
	}
	return order, items, nil
}

// GetVendorOrder returns an order only when it belongs to the authenticated
// vendor. The vendor user id is resolved to its vendors.id first.
func (s *Service) GetVendorOrder(ctx context.Context, vendorUserID, orderID string) (*ordersdomain.Order, []ordersdomain.OrderItem, error) {
	order, items, err := s.Repo.GetOrder(ctx, orderID)
	if err != nil {
		if repository.IsOrderNotFound(err) {
			return nil, nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Order not found")
		}
		return nil, nil, err
	}
	vendorID, err := s.resolveVendorID(ctx, vendorUserID)
	if err != nil {
		return nil, nil, err
	}
	if order.VendorID != vendorID {
		return nil, nil, httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this vendor")
	}
	return order, items, nil
}

func (s *Service) AcceptOrder(ctx context.Context, vendorUserID, orderID, requestID string) error {
	order, _, err := s.Repo.GetOrder(ctx, orderID)
	if err != nil {
		if repository.IsOrderNotFound(err) {
			return httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Order not found")
		}
		return err
	}

	vendorID, err := s.resolveVendorID(ctx, vendorUserID)
	if err != nil {
		return err
	}
	if order.VendorID != vendorID {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this vendor")
	}

	if order.OrderStatus != ordersdomain.OrderStatusPlaced {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Order cannot be accepted in current state")
	}

	// Check vendor approval and online status
	vendorProfile, err := s.OnboardingSvc.GetVendorProfile(ctx, vendorUserID)
	if err != nil {
		return err
	}
	if vendorProfile.ApprovalStatus != onboardingdomain.StatusApproved {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.Code("PROFILE_NOT_APPROVED"), "Vendor not approved")
	}

	if vendorProfile.OnlineStatus != onboardingdomain.Online {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Vendor is offline")
	}

	if order.VendorResponseExpiresAt != nil && time.Now().After(*order.VendorResponseExpiresAt) {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("ORDER_RESPONSE_EXPIRED"), "Vendor response deadline expired")
	}

	// Reserve stock for all items using inventory service
	orderItems, err := s.Repo.GetOrderItems(ctx, orderID)
	if err != nil {
		return err
	}

	reservationLines := make([]inventorydomain.ReservationLine, len(orderItems))
	for i, item := range orderItems {
		reservationLines[i] = inventorydomain.ReservationLine{
			OrderItemID: item.ID,
			ProductID:   item.ProductID,
			Quantity:    item.Quantity,
		}
	}

	idempotencyKey := fmt.Sprintf("reserve-%s", orderID)
	reserveInput := inventorydomain.ReserveInput{
		IdempotencyKey: idempotencyKey,
		OwnerUserID:    vendorUserID,
		OrderID:        orderID,
		ActorType:      "vendor",
		Lines:          reservationLines,
		RequestID:      requestID,
	}

	if _, err = s.InventorySvc.Reserve(ctx, reserveInput); err != nil {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INSUFFICIENT_STOCK"), err.Error())
	}

	if err := s.Repo.UpdateOrderStatus(ctx, orderID, ordersdomain.OrderStatusAccepted, vendorUserID, "vendor", nil); err != nil {
		// If status update fails, release reservation
		releaseInput := inventorydomain.ReleaseInput{
			OrderItemID:    reservationLines[0].OrderItemID,
			IdempotencyKey: fmt.Sprintf("release-%s", orderID),
			Reason:         "Order acceptance failed",
			ActorUserID:    vendorUserID,
			ActorType:      "system",
			RequestID:      requestID,
		}
		for _, line := range reservationLines {
			releaseInput.OrderItemID = line.OrderItemID
			if _, err := s.InventorySvc.Release(ctx, releaseInput); err != nil {
				// Log but continue
			}
		}
		return err
	}

	if order.PaymentMethod == ordersdomain.PaymentMethodUPI {
		paymentExpiresAt := time.Now().Add(paymentTimeout)
		if err := s.Repo.SetOrderPaymentDeadline(ctx, orderID, paymentExpiresAt); err != nil {
			return err
		}
		_ = s.Repo.UpdateOrderPaymentStatus(ctx, orderID, ordersdomain.PaymentStatusPending)
	}

	_ = s.Audit.Log(ctx, &vendorUserID, "vendor", "order.accept", "order", &orderID, nil,
		map[string]any{"order_number": order.OrderNumber}, "", requestID)

	return nil
}

func (s *Service) RejectOrder(ctx context.Context, vendorUserID, orderID, reason, requestID string) error {
	order, _, err := s.Repo.GetOrder(ctx, orderID)
	if err != nil {
		if repository.IsOrderNotFound(err) {
			return httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Order not found")
		}
		return err
	}

	vendorID, err := s.resolveVendorID(ctx, vendorUserID)
	if err != nil {
		return err
	}
	if order.VendorID != vendorID {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this vendor")
	}

	if order.OrderStatus != ordersdomain.OrderStatusPlaced {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Order cannot be rejected in current state")
	}

	if err := s.Repo.UpdateOrderStatus(ctx, orderID, ordersdomain.OrderStatusRejected, vendorUserID, "vendor", &reason); err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &vendorUserID, "vendor", "order.reject", "order", &orderID, nil,
		map[string]any{"order_number": order.OrderNumber, "reason": reason}, "", requestID)

	return nil
}

func (s *Service) StartPreparation(ctx context.Context, vendorUserID, orderID, requestID string) error {
	order, _, err := s.Repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	vendorID, err := s.resolveVendorID(ctx, vendorUserID)
	if err != nil {
		return err
	}
	if order.VendorID != vendorID {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this vendor")
	}

	if order.PaymentMethod == ordersdomain.PaymentMethodUPI && order.PaymentStatus != ordersdomain.PaymentStatusPaid {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("PAYMENT_NOT_VERIFIED"), "Payment not completed")
	}

	if order.OrderStatus != ordersdomain.OrderStatusAccepted {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Order must be accepted first")
	}

	if err := s.Repo.UpdateOrderStatus(ctx, orderID, ordersdomain.OrderStatusPreparing, vendorUserID, "vendor", nil); err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &vendorUserID, "vendor", "order.start_preparation", "order", &orderID, nil,
		map[string]any{"order_number": order.OrderNumber}, "", requestID)

	return nil
}

func (s *Service) MarkReady(ctx context.Context, vendorUserID, orderID, requestID string) error {
	order, _, err := s.Repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	vendorID, err := s.resolveVendorID(ctx, vendorUserID)
	if err != nil {
		return err
	}
	if order.VendorID != vendorID {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this vendor")
	}

	if order.OrderStatus != ordersdomain.OrderStatusPreparing {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Order must be in preparing state")
	}

	var readyErr error
	if order.FulfilmentType == ordersdomain.FulfilmentDelivery {
		readyErr = s.Repo.MarkDeliveryReady(ctx, orderID, vendorUserID)
	} else {
		readyErr = s.Repo.UpdateOrderStatus(ctx, orderID, ordersdomain.OrderStatusReady, vendorUserID, "vendor", nil)
	}
	if errors.Is(readyErr, repository.ErrDeliverySnapshotUnavailable) {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("DELIVERY_SNAPSHOT_UNAVAILABLE"), "Delivery address or road distance is unavailable for this order")
	}
	if errors.Is(readyErr, repository.ErrEarningRatesUnavailable) {
		return httpxerrors.New(http.StatusServiceUnavailable, httpxerrors.Code("AGENT_EARNING_RATES_UNAVAILABLE"), "Agent earning rates are not configured")
	}
	if err := readyErr; err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &vendorUserID, "vendor", "order.ready", "order", &orderID, nil,
		map[string]any{"order_number": order.OrderNumber}, "", requestID)

	return nil
}

func (s *Service) MarkPickedUp(ctx context.Context, vendorUserID, orderID, requestID string) error {
	order, items, err := s.Repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	vendorID, err := s.resolveVendorID(ctx, vendorUserID)
	if err != nil {
		return err
	}
	if order.VendorID != vendorID {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this vendor")
	}

	if order.FulfilmentType != ordersdomain.FulfilmentPickup {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("FULFILMENT_NOT_ENABLED"), "Only pickup orders can be marked picked up")
	}

	if order.OrderStatus != ordersdomain.OrderStatusReady {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Order must be ready first")
	}

	// Consume reserved stock
	consumeLines := make([]inventorydomain.ReservationLine, len(items))
	for i, item := range items {
		consumeLines[i] = inventorydomain.ReservationLine{
			OrderItemID: item.ID,
			ProductID:   item.ProductID,
			Quantity:    item.Quantity,
		}
	}

	idempotencyKey := fmt.Sprintf("consume-%s", orderID)
	consumeInput := inventorydomain.ConsumeInput{
		OrderItemID:    consumeLines[0].OrderItemID,
		IdempotencyKey: idempotencyKey,
		ActorUserID:    vendorUserID,
		ActorType:      "vendor",
		RequestID:      requestID,
	}

	for _, line := range consumeLines {
		consumeInput.OrderItemID = line.OrderItemID
		if _, err := s.InventorySvc.Consume(ctx, consumeInput); err != nil {
			return err
		}
	}

	if err := s.Repo.UpdateOrderStatus(ctx, orderID, ordersdomain.OrderStatusDelivered, vendorUserID, "vendor", nil); err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &vendorUserID, "vendor", "order.picked_up", "order", &orderID, nil,
		map[string]any{"order_number": order.OrderNumber}, "", requestID)

	return nil
}

func (s *Service) CustomerCancelOrder(ctx context.Context, customerUserID, orderID, requestID string) error {
	order, _, err := s.Repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	if order.CustomerUserID != customerUserID {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this customer")
	}

	if order.OrderStatus == ordersdomain.OrderStatusPlaced {
		if err := s.Repo.UpdateOrderStatus(ctx, orderID, ordersdomain.OrderStatusCancelled, customerUserID, "customer", ptr("Customer cancelled")); err != nil {
			return err
		}
		return nil
	}

	if order.OrderStatus == ordersdomain.OrderStatusAccepted {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Cancellation requires vendor approval after acceptance")
	}

	return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Order cannot be cancelled after preparation started")
}

// ExpireUnansweredOrders transitions placed orders whose vendor response
// window has elapsed to timed_out. It is safe to run repeatedly.
func (s *Service) ExpireUnansweredOrders(ctx context.Context) (int, error) {
	ids, err := s.Repo.ListExpiredPlacedOrderIDs(ctx, time.Now(), 100)
	if err != nil {
		return 0, err
	}
	expired := 0
	for _, id := range ids {
		reason := "Vendor response window expired"
		if err := s.Repo.UpdateOrderStatus(ctx, id, ordersdomain.OrderStatusTimedOut, "system", "system", &reason); err != nil {
			continue
		}
		expired++
	}
	return expired, nil
}

// ExpireUnpaidOrders closes accepted UPI orders whose payment window elapsed.
// Payment status moves to expired before the order is cancelled so the reason
// is observable. It is safe to run repeatedly.
func (s *Service) ExpireUnpaidOrders(ctx context.Context) (int, error) {
	ids, err := s.Repo.ListExpiredUnpaidOrderIDs(ctx, time.Now(), 100)
	if err != nil {
		return 0, err
	}
	expired := 0
	for _, id := range ids {
		if err := s.Repo.UpdateOrderPaymentStatus(ctx, id, ordersdomain.PaymentStatusExpired); err != nil {
			continue
		}
		reason := "Payment window expired"
		if err := s.Repo.UpdateOrderStatus(ctx, id, ordersdomain.OrderStatusCancelled, "system", "system", &reason); err != nil {
			continue
		}
		expired++
	}
	return expired, nil
}

func (s *Service) generateOrderNumber() string {
	now := time.Now()
	suffix := fmt.Sprintf("%06d", rand.Intn(1000000))
	return fmt.Sprintf("%s%s%s", orderNumberPrefix, now.Format("0601021504"), suffix)
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func ptr[T any](v T) *T { return &v }

func parseMoney(s string) ordersdomain.Money {
	var m ordersdomain.Money
	// Use the Money type's UnmarshalJSON by creating a temporary JSON
	_ = m.UnmarshalJSON([]byte(`"` + s + `"`))
	return m
}

func parseMoneyPaise(s string) int64 {
	m := parseMoney(s)
	return m.Paise
}

// commissionSettings reads the current platform rate for each new order.
// The nil database path supports isolated service tests that do not construct a DB.
func (s *Service) commissionSettings(ctx context.Context) (string, int, error) {
	if s.Audit.DB == nil {
		return "order_subtotal", 500, nil
	}
	var basis string
	var points int
	err := s.Audit.DB.QueryRowContext(ctx, `SELECT basis,rate_basis_points FROM commission_settings WHERE id=TRUE`).Scan(&basis, &points)
	if err != nil {
		return "", 0, err
	}
	return basis, points, nil
}

func calculateCommission(subtotalPaise, totalPaise int64, basis string, rateBasisPoints int) int64 {
	base := subtotalPaise
	if basis == "total_order_amount" {
		base = totalPaise
	}
	return (base*int64(rateBasisPoints) + 5000) / 10000
}
