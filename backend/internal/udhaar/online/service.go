package online

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
)

type Service struct {
	DB     *sql.DB
	Config *config.Config
	HTTP   *http.Client
}
type Intent struct {
	ID              string `json:"id"`
	AmountPaise     int64  `json:"amount_paise"`
	ProviderOrderID string `json:"provider_order_id"`
	CheckoutKeyID   string `json:"checkout_key_id"`
	Status          string `json:"status"`
}

func (s *Service) ready() bool {
	return s.Config != nil && s.Config.RazorpayMode == "test" && s.Config.RazorpayKeyID != "" && s.Config.RazorpayKeySecret != ""
}
func (s *Service) httpClient() *http.Client {
	if s.HTTP != nil {
		return s.HTTP
	}
	return &http.Client{Timeout: 15 * time.Second}
}
func (s *Service) Create(ctx context.Context, customerID, accountID string, amountPaise int64) (Intent, error) {
	if !s.ready() {
		return Intent{}, httpxerrors.New(http.StatusServiceUnavailable, "PROVIDER_UNAVAILABLE", "Razorpay Test Mode is not configured")
	}
	if amountPaise <= 0 {
		return Intent{}, httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Amount must be positive")
	}
	var balance int64
	err := s.DB.QueryRowContext(ctx, `SELECT (outstanding_balance*100)::bigint FROM vendor_customer_credit WHERE id=$1 AND customer_user_id=$2 AND approved=true`, accountID, customerID).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return Intent{}, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Credit account not found")
	}
	if err != nil {
		return Intent{}, err
	}
	if amountPaise > balance {
		return Intent{}, httpxerrors.New(http.StatusConflict, "REPAYMENT_EXCEEDS_BALANCE", "Amount exceeds current Udhaar balance")
	}
	receipt := fmt.Sprintf("udhaar-%d", time.Now().UnixNano())
	payload, _ := json.Marshal(map[string]any{"amount": amountPaise, "currency": "INR", "receipt": receipt, "payment_capture": 1})
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.Config.RazorpayBaseURL()+"/orders", bytes.NewReader(payload))
	if err != nil {
		return Intent{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.SetBasicAuth(s.Config.RazorpayKeyID, s.Config.RazorpayKeySecret)
	response, err := s.httpClient().Do(request)
	if err != nil {
		return Intent{}, httpxerrors.New(http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "Payment provider unavailable")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return Intent{}, httpxerrors.New(http.StatusBadGateway, "PROVIDER_ERROR", "Payment provider rejected the request")
	}
	var provider struct {
		ID       string `json:"id"`
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&provider); err != nil || provider.ID == "" || provider.Amount != amountPaise || provider.Currency != "INR" {
		return Intent{}, httpxerrors.New(http.StatusBadGateway, "PROVIDER_ERROR", "Invalid provider response")
	}
	intent := Intent{AmountPaise: amountPaise, ProviderOrderID: provider.ID, CheckoutKeyID: s.Config.RazorpayKeyID, Status: "created"}
	err = s.DB.QueryRowContext(ctx, `INSERT INTO udhaar_online_repayments(credit_account_id,customer_user_id,amount,provider_order_id) VALUES($1,$2,($3::numeric/100),$4) RETURNING id`, accountID, customerID, amountPaise, provider.ID).Scan(&intent.ID)
	return intent, err
}
func (s *Service) Verify(ctx context.Context, customerID, providerOrderID, providerPaymentID, signature string) (string, error) {
	if !s.ready() {
		return "", httpxerrors.New(http.StatusServiceUnavailable, "PROVIDER_UNAVAILABLE", "Razorpay Test Mode is not configured")
	}
	var owner string
	if err := s.DB.QueryRowContext(ctx, `SELECT customer_user_id FROM udhaar_online_repayments WHERE provider_order_id=$1`, providerOrderID).Scan(&owner); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Repayment not found")
		}
		return "", err
	}
	if owner != customerID {
		return "", httpxerrors.New(http.StatusForbidden, "FORBIDDEN", "Repayment does not belong to this customer")
	}
	mac := hmac.New(sha256.New, []byte(s.Config.RazorpayKeySecret))
	mac.Write([]byte(providerOrderID + "|" + providerPaymentID))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return "", httpxerrors.New(http.StatusBadRequest, "PAYMENT_NOT_VERIFIED", "Invalid payment signature")
	}
	return s.capture(ctx, providerOrderID, providerPaymentID)
}
func (s *Service) capture(ctx context.Context, orderID, paymentID string) (string, error) {
	if paymentID == "" || strings.ContainsAny(paymentID, "/?#") {
		return "", httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid payment reference")
	}
	endpoint := s.Config.RazorpayBaseURL() + "/payments/" + url.PathEscape(paymentID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(s.Config.RazorpayKeyID, s.Config.RazorpayKeySecret)
	resp, err := s.httpClient().Do(req)
	if err != nil {
		return "", httpxerrors.New(http.StatusBadGateway, "PROVIDER_UNAVAILABLE", "Payment provider unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", httpxerrors.New(http.StatusBadGateway, "PROVIDER_ERROR", "Could not verify payment with provider")
	}
	var payment struct {
		ID       string `json:"id"`
		OrderID  string `json:"order_id"`
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
		Status   string `json:"status"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payment); err != nil {
		return "", httpxerrors.New(http.StatusBadGateway, "PROVIDER_ERROR", "Invalid provider response")
	}
	if payment.ID != paymentID || payment.OrderID != orderID || payment.Currency != "INR" || payment.Status != "captured" {
		return "", httpxerrors.New(http.StatusConflict, "PAYMENT_NOT_CAPTURED", "Payment is not captured for this repayment")
	}
	return s.post(ctx, orderID, paymentID, payment.Amount)
}
func (s *Service) post(ctx context.Context, orderID, paymentID string, paidPaise int64) (string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var id, accountID, customerID, status string
	var expectedPaise int64
	var prior sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT id,credit_account_id,customer_user_id,(amount*100)::bigint,status,provider_payment_id FROM udhaar_online_repayments WHERE provider_order_id=$1 FOR UPDATE`, orderID).Scan(&id, &accountID, &customerID, &expectedPaise, &status, &prior)
	if err != nil {
		return "", err
	}
	if status == "paid" {
		if prior.String != paymentID {
			return "", httpxerrors.New(http.StatusConflict, "PAYMENT_MISMATCH", "Different payment already posted")
		}
		return status, tx.Commit()
	}
	if status == "needs_reconciliation" {
		return status, tx.Commit()
	}
	if expectedPaise != paidPaise {
		return "", httpxerrors.New(http.StatusConflict, "PAYMENT_MISMATCH", "Payment amount does not match repayment")
	}
	var balance int64
	err = tx.QueryRowContext(ctx, `SELECT (outstanding_balance*100)::bigint FROM vendor_customer_credit WHERE id=$1 FOR UPDATE`, accountID).Scan(&balance)
	if err != nil {
		return "", err
	}
	if paidPaise > balance {
		_, err = tx.ExecContext(ctx, `UPDATE udhaar_online_repayments SET status='needs_reconciliation',provider_payment_id=$2,verified_at=NOW() WHERE id=$1`, id, paymentID)
		if err != nil {
			return "", err
		}
		if err = tx.Commit(); err != nil {
			return "", err
		}
		return "needs_reconciliation", nil
	}
	var ledgerID string
	err = tx.QueryRowContext(ctx, `INSERT INTO credit_transactions(credit_account_id,transaction_type,amount,balance_after,actor_user_id,reference_type,reference_id,idempotency_key,created_at)
 VALUES($1,'repayment',($2::numeric/100),($3::numeric/100),$4,'razorpay_repayment',$5,$6,NOW()) RETURNING id`, accountID, paidPaise, balance-paidPaise, customerID, id, "upi-"+id).Scan(&ledgerID)
	if err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE vendor_customer_credit SET outstanding_balance=($2::numeric/100),updated_at=NOW() WHERE id=$1`, accountID, balance-paidPaise); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE udhaar_online_repayments SET status='paid',provider_payment_id=$2,credit_transaction_id=$3,verified_at=NOW() WHERE id=$1`, id, paymentID, ledgerID); err != nil {
		return "", err
	}
	return "paid", tx.Commit()
}

// Webhook accepts only signed captured-payment events. Fetching the payment
// from Razorpay again prevents a forged or incomplete payload posting credit.
func (s *Service) Webhook(ctx context.Context, body []byte, signature string) (string, error) {
	if s.Config == nil || s.Config.RazorpayWebhookSecret == "" {
		return "", httpxerrors.New(http.StatusServiceUnavailable, "PROVIDER_UNAVAILABLE", "Webhook secret is not configured")
	}
	mac := hmac.New(sha256.New, []byte(s.Config.RazorpayWebhookSecret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return "", httpxerrors.New(http.StatusBadRequest, "PAYMENT_NOT_VERIFIED", "Invalid webhook signature")
	}
	var event struct {
		Event   string `json:"event"`
		Payload struct {
			Payment struct {
				Entity struct {
					ID      string `json:"id"`
					OrderID string `json:"order_id"`
				} `json:"entity"`
			} `json:"payment"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return "", httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid webhook payload")
	}
	if event.Event != "payment.captured" {
		return "ignored", nil
	}
	if event.Payload.Payment.Entity.OrderID == "" || event.Payload.Payment.Entity.ID == "" {
		return "", httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Missing payment reference")
	}
	var exists bool
	if err := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM udhaar_online_repayments WHERE provider_order_id=$1)`, event.Payload.Payment.Entity.OrderID).Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		return "ignored", nil
	}
	return s.capture(ctx, event.Payload.Payment.Entity.OrderID, event.Payload.Payment.Entity.ID)
}
