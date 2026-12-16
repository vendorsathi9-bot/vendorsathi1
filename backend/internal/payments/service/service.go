package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	ordersdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/domain"
	ordersrepository "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/repository"
	ordersservice "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/service"
	paymentsdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/domain"
	paymentsrepository "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/repository"
)

const (
	razorpayTestMode   = true
	razorpayTimeout    = 10 * time.Minute
	paymentVerifyRetry = 3
)

type Service struct {
	Repo      paymentsrepository.Repository
	OrderRepo ordersrepository.Repository
	OrderSvc  *ordersservice.Service
	Config    *config.Config
	Audit     audit.Logger
}

func New(
	repo paymentsrepository.Repository,
	orderRepo ordersrepository.Repository,
	orderSvc *ordersservice.Service,
	cfg *config.Config,
	auditLogger audit.Logger,
) *Service {
	return &Service{
		Repo:      repo,
		OrderRepo: orderRepo,
		OrderSvc:  orderSvc,
		Config:    cfg,
		Audit:     auditLogger,
	}
}

func (s *Service) CreateRazorpayPayment(ctx context.Context, customerUserID, orderID string) (*paymentsdomain.RazorpayCreateResponse, error) {
	order, _, err := s.OrderSvc.GetCustomerOrder(ctx, customerUserID, orderID)
	if err != nil {
		return nil, err
	}

	if order.PaymentMethod != ordersdomain.PaymentMethodUPI {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Order is not a UPI payment")
	}

	if order.PaymentStatus != ordersdomain.PaymentStatusPending {
		return nil, httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Payment not in pending state")
	}

	if order.OrderStatus != ordersdomain.OrderStatusAccepted {
		return nil, httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Order must be accepted first")
	}

	// Fail closed before any state is written when the provider is not
	// configured. A missing integration must never look like a payment.
	if !s.Config.RazorpayEnabled() {
		return nil, httpxerrors.New(http.StatusServiceUnavailable, httpxerrors.CodeServiceUnavailable, "Payment provider not configured")
	}

	if existing, err := s.Repo.GetPaymentByOrderID(ctx, orderID); err == nil && existing != nil {
		if existing.ProviderOrderReference == nil || *existing.ProviderOrderReference == "" {
			return nil, httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Payment is in an inconsistent state")
		}
		return s.buildRazorpayResponse(existing), nil
	} else if err != nil && !paymentsrepository.IsPaymentNotFound(err) {
		return nil, err
	}

	providerOrderID, err := s.createProviderOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	expiresAt := now.Add(razorpayTimeout)
	payment := &paymentsdomain.Payment{
		ID:                     newUUID(),
		OrderID:                orderID,
		Method:                 string(paymentsdomain.PaymentMethodUPI),
		Provider:               ptr("razorpay"),
		ProviderOrderReference: &providerOrderID,
		Amount:                 toPaymentsMoney(order.Total),
		Currency:               order.Currency,
		Status:                 "pending",
		ExpiresAt:              &expiresAt,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	if err := s.Repo.CreatePayment(ctx, payment); err != nil {
		return nil, err
	}

	_ = s.Audit.Log(ctx, &customerUserID, "customer", "payment.create", "payment", &payment.ID, nil,
		map[string]any{"order_id": orderID, "provider_order_id": providerOrderID}, "", "")

	return s.buildRazorpayResponse(payment), nil
}

// createProviderOrder performs the real Razorpay order creation call. Any
// transport or provider failure is surfaced as a provider error; the caller
// never receives a fabricated provider reference.
func (s *Service) createProviderOrder(ctx context.Context, order *ordersdomain.Order) (string, error) {
	body := map[string]any{
		"amount":          order.Total.Paise,
		"currency":        order.Currency,
		"receipt":         order.OrderNumber,
		"payment_capture": 1,
		"notes": map[string]string{
			"order_id": order.ID,
		},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, s.Config.RazorpayBaseURL()+"/orders", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(s.Config.RazorpayKeyID, s.Config.RazorpayKeySecret)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", httpxerrors.New(http.StatusBadGateway, httpxerrors.Code("PROVIDER_UNAVAILABLE"), "Payment provider unavailable")
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", httpxerrors.New(http.StatusBadGateway, httpxerrors.Code("PROVIDER_ERROR"), "Payment provider rejected the request")
	}
	var parsed struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil || parsed.ID == "" {
		return "", httpxerrors.New(http.StatusBadGateway, httpxerrors.Code("PROVIDER_ERROR"), "Payment provider returned an invalid response")
	}
	return parsed.ID, nil
}

func (s *Service) VerifyRazorpayPayment(ctx context.Context, customerUserID string, req paymentsdomain.RazorpayVerifyRequest) (*paymentsdomain.Payment, error) {
	if !s.Config.RazorpayEnabled() {
		return nil, httpxerrors.New(http.StatusServiceUnavailable, httpxerrors.CodeServiceUnavailable, "Payment provider not configured")
	}

	payment, err := s.Repo.GetPaymentByProviderOrderID(ctx, req.ProviderOrderID)
	if err != nil {
		if paymentsrepository.IsPaymentNotFound(err) {
			return nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Payment not found")
		}
		return nil, err
	}

	// Ownership is derived from the order, never from the request body.
	if _, _, err := s.OrderSvc.GetCustomerOrder(ctx, customerUserID, payment.OrderID); err != nil {
		return nil, err
	}

	expectedSig := s.computeRazorpaySignature(req.ProviderOrderID, req.ProviderPaymentID)
	if !hmac.Equal([]byte(expectedSig), []byte(req.Signature)) {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.Code("PAYMENT_NOT_VERIFIED"), "Invalid signature")
	}

	if payment.Status == "paid" {
		return payment, nil
	}

	now := time.Now()
	if err := s.Repo.UpdatePaymentStatus(ctx, payment.ID, "paid", &now); err != nil {
		return nil, err
	}
	if err := s.Repo.UpdatePaymentVerified(ctx, payment.ID); err != nil {
		return nil, err
	}
	if err := s.Repo.UpdatePaymentProviderRefs(ctx, payment.ID, nil, &req.ProviderPaymentID); err != nil {
		return nil, err
	}

	if err := s.OrderSvc.UpdateOrderPaymentStatus(ctx, payment.OrderID, ordersdomain.PaymentStatusPaid); err != nil {
		return nil, err
	}

	_ = s.Audit.Log(ctx, &customerUserID, "customer", "payment.verified", "payment", &payment.ID, nil,
		map[string]any{"provider_payment_id": req.ProviderPaymentID}, "", "")

	return s.Repo.GetPayment(ctx, payment.ID)
}

// RecordCashPayment marks a delivered cash order as paid. Only the owning
// vendor may confirm handover, and the operation is idempotent.
func (s *Service) RecordCashPayment(ctx context.Context, vendorUserID, orderID, requestID string) error {
	order, _, err := s.OrderSvc.GetVendorOrder(ctx, vendorUserID, orderID)
	if err != nil {
		return err
	}
	if order.PaymentMethod != ordersdomain.PaymentMethodCash {
		return httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Order is not a cash payment")
	}
	if order.FulfilmentType == ordersdomain.FulfilmentDelivery {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("CASH_HANDOVER_REQUIRED"), "Agent cash handover must be confirmed by the vendor")
	}
	if order.OrderStatus != ordersdomain.OrderStatusDelivered {
		return httpxerrors.New(http.StatusConflict, httpxerrors.Code("INVALID_STATE_TRANSITION"), "Cash can be recorded only after handover")
	}
	if order.PaymentStatus == ordersdomain.PaymentStatusPaid {
		return nil
	}
	if err := s.OrderSvc.UpdateOrderPaymentStatus(ctx, orderID, ordersdomain.PaymentStatusPaid); err != nil {
		return err
	}
	_ = s.Audit.Log(ctx, &vendorUserID, "vendor", "payment.cash_recorded", "order", &orderID, nil, nil, "", requestID)
	return nil
}

// GetOrderPayment returns the payment record for an order after the caller has
// been authorized against that order by the HTTP layer.
func (s *Service) GetOrderPayment(ctx context.Context, orderID string) (*paymentsdomain.Payment, error) {
	payment, err := s.Repo.GetPaymentByOrderID(ctx, orderID)
	if err != nil {
		if paymentsrepository.IsPaymentNotFound(err) {
			return nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Payment not found")
		}
		return nil, err
	}
	return payment, nil
}

func (s *Service) ProcessRazorpayWebhook(ctx context.Context, providerEventID, eventType string, payload []byte, signature string) error {
	// A webhook without a configured secret can never be authenticated, so it
	// must fail closed rather than trusting an HMAC computed with an empty key.
	if s.Config.RazorpayWebhookSecret == "" {
		return httpxerrors.New(http.StatusServiceUnavailable, httpxerrors.CodeServiceUnavailable, "Webhook provider not configured")
	}
	if providerEventID == "" {
		return httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Missing provider event id")
	}

	signatureValid := s.verifyWebhookSignature(payload, signature)

	// Idempotency: an already-processed event is a no-op. A previously failed
	// event may be retried against the same stored row.
	var event *paymentsdomain.WebhookEvent
	existing, err := s.Repo.GetWebhookEvent(ctx, providerEventID)
	if err == nil && existing != nil {
		if existing.ProcessingStatus == "processed" {
			return nil
		}
		event = existing
	} else {
		event = &paymentsdomain.WebhookEvent{
			ID:               newUUID(),
			Provider:         "razorpay",
			ProviderEventID:  providerEventID,
			EventType:        eventType,
			SignatureValid:   signatureValid,
			ProcessingStatus: "received",
			ReceivedAt:       time.Now(),
			PayloadRedacted:  payload,
		}
		if err := s.Repo.CreateWebhookEvent(ctx, event); err != nil {
			return err
		}
	}

	if !signatureValid {
		_ = s.Repo.UpdateWebhookEventStatus(ctx, event.ID, "failed")
		return httpxerrors.New(http.StatusBadRequest, httpxerrors.Code("PAYMENT_NOT_VERIFIED"), "Invalid webhook signature")
	}

	var processErr error
	switch eventType {
	case "payment.captured":
		processErr = s.handlePaymentCaptured(ctx, event, payload)
	case "payment.failed":
		processErr = s.handlePaymentFailed(ctx, event, payload)
	case "order.paid":
		processErr = s.handleOrderPaid(ctx, event, payload)
	default:
		// Unknown event types are acknowledged but not applied.
	}

	if processErr != nil {
		_ = s.Repo.UpdateWebhookEventStatus(ctx, event.ID, "failed")
		return processErr
	}
	_ = s.Repo.UpdateWebhookEventStatus(ctx, event.ID, "processed")
	return nil
}

func (s *Service) handlePaymentCaptured(ctx context.Context, event *paymentsdomain.WebhookEvent, payload []byte) error {
	var data struct {
		Payload struct {
			Payment struct {
				ID         string `json:"id"`
				OrderID    string `json:"order_id"`
				Amount     int    `json:"amount"`
				Currency   string `json:"currency"`
				Status     string `json:"status"`
				CapturedAt int64  `json:"captured_at"`
			} `json:"payment"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(payload, &data); err != nil {
		return httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Malformed webhook payload")
	}

	paymentID := data.Payload.Payment.ID
	providerOrderID := data.Payload.Payment.OrderID

	payment, err := s.Repo.GetPaymentByProviderOrderID(ctx, providerOrderID)
	if err != nil {
		return httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Payment not found for webhook")
	}

	// The signed payload must match the payment we created. A mismatch is a
	// provider/data integrity failure, never a success.
	if int64(data.Payload.Payment.Amount) != payment.Amount.Paise || (data.Payload.Payment.Currency != "" && data.Payload.Payment.Currency != payment.Currency) {
		return httpxerrors.New(http.StatusBadRequest, httpxerrors.Code("PAYMENT_AMOUNT_MISMATCH"), "Webhook amount does not match payment")
	}

	if payment.Status == "paid" {
		return nil
	}

	verifiedAt := time.Now()
	if err := s.Repo.UpdatePaymentStatus(ctx, payment.ID, "paid", &verifiedAt); err != nil {
		return err
	}
	if err := s.Repo.UpdatePaymentVerified(ctx, payment.ID); err != nil {
		return err
	}
	if err := s.Repo.UpdatePaymentProviderRefs(ctx, payment.ID, nil, &paymentID); err != nil {
		return err
	}
	if err := s.OrderSvc.UpdateOrderPaymentStatus(ctx, payment.OrderID, ordersdomain.PaymentStatusPaid); err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, nil, "system", "payment.captured", "payment", &payment.ID, nil,
		map[string]any{"provider_payment_id": paymentID}, "", "")
	return nil
}

func (s *Service) handlePaymentFailed(ctx context.Context, event *paymentsdomain.WebhookEvent, payload []byte) error {
	var data struct {
		Payload struct {
			Payment struct {
				ID        string `json:"id"`
				OrderID   string `json:"order_id"`
				ErrorCode string `json:"error_code"`
			} `json:"payment"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(payload, &data); err != nil {
		return httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Malformed webhook payload")
	}

	providerOrderID := data.Payload.Payment.OrderID
	payment, err := s.Repo.GetPaymentByProviderOrderID(ctx, providerOrderID)
	if err != nil {
		return httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Payment not found for webhook")
	}
	if payment.Status == "failed" {
		return nil
	}
	if err := s.Repo.UpdatePaymentStatus(ctx, payment.ID, "failed", nil); err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, nil, "system", "payment.failed", "payment", &payment.ID, nil,
		map[string]any{"error_code": data.Payload.Payment.ErrorCode}, "", "")
	return nil
}

func (s *Service) handleOrderPaid(ctx context.Context, event *paymentsdomain.WebhookEvent, payload []byte) error {
	// The order.paid event carries no state we need beyond payment.captured,
	// which Razorpay also sends. Acknowledge it without side effects.
	return nil
}

func (s *Service) computeRazorpaySignature(providerOrderID, providerPaymentID string) string {
	// Razorpay signature = HMAC_SHA256(providerOrderID + "|" + providerPaymentID, razorpaySecret)
	msg := fmt.Sprintf("%s|%s", providerOrderID, providerPaymentID)
	h := hmac.New(sha256.New, []byte(s.Config.RazorpayKeySecret))
	h.Write([]byte(msg))
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Service) verifyWebhookSignature(payload []byte, signature string) bool {
	h := hmac.New(sha256.New, []byte(s.Config.RazorpayWebhookSecret))
	h.Write(payload)
	expected := hex.EncodeToString(h.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

func (s *Service) buildRazorpayResponse(payment *paymentsdomain.Payment) *paymentsdomain.RazorpayCreateResponse {
	return &paymentsdomain.RazorpayCreateResponse{
		PaymentID:       payment.ID,
		Provider:        *payment.Provider,
		ProviderOrderID: *payment.ProviderOrderReference,
		Amount:          payment.Amount.String(),
		Currency:        payment.Currency,
		Status:          payment.Status,
		ExpiresAt:       payment.ExpiresAt.Format(time.RFC3339),
		CheckoutKeyID:   s.Config.RazorpayKeyID,
	}
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func ptr[T any](v T) *T { return &v }

func toPaymentsMoney(m ordersdomain.Money) paymentsdomain.Money {
	return paymentsdomain.NewMoney(m.Paise)
}
