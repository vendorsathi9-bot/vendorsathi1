package handlers

import (
	"net/http"
	"strconv"
	"strings"

	cartdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/domain"
	cartservice "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/service"
	customerdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/domain"
	customerservice "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/service"
	discoverydomain "github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/domain"
	discoveryservice "github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/service"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

type CustomerHandler struct {
	CustomerSvc  *customerservice.Service
	DiscoverySvc *discoveryservice.Service
	CartSvc      *cartservice.Service
}

func (h *CustomerHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	if err := h.CustomerSvc.UpdateCustomerName(r.Context(), user.ID, req.Name); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"name": strings.TrimSpace(req.Name)})
}

// Address request/response types
type addressRequest struct {
	HouseBuilding string `json:"house_building"`
	Street        string `json:"street"`
	Locality      string `json:"locality"`
	City          string `json:"city"`
	State         string `json:"state"`
	Pincode       string `json:"pincode"`
}

type addressResponse struct {
	Address customerdomain.CustomerAddress `json:"address"`
}

type servicePincodeRequest struct {
	Pincode   string   `json:"pincode"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}

type servicePincodeResponse struct {
	Pincode customerdomain.ServicePincode `json:"pincode"`
}

type servicePincodeListResponse struct {
	Pincodes []customerdomain.ServicePincode `json:"pincodes"`
}

type serviceabilityResponse struct {
	Serviceability customerdomain.ServiceabilityResponse `json:"serviceability"`
}

// Discovery types
type discoverVendorsResponse struct {
	Vendors []discoverydomain.DiscoveryVendor `json:"vendors"`
	Cursor  string                            `json:"cursor,omitempty"`
}

type discoverProductsResponse struct {
	Products []discoverydomain.DiscoveryProduct `json:"products"`
	Cursor   string                             `json:"cursor,omitempty"`
}

type vendorProductsResponse struct {
	Products []discoverydomain.DiscoveryProduct `json:"products"`
	Cursor   string                             `json:"cursor,omitempty"`
}

// Cart types
type cartValidateRequest struct {
	Items []cartdomain.CartItem `json:"items"`
}

type cartValidateResponse struct {
	Response cartdomain.CartValidateResponse `json:"response"`
}

type cartQuoteRequest struct {
	Items          []cartdomain.CartItem `json:"items"`
	FulfilmentType string                `json:"fulfilment_type"`
}

type cartQuoteResponse struct {
	Response cartdomain.CartQuoteResponse `json:"response"`
}

func (h *CustomerHandler) GetAddress(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())
	addr, err := h.CustomerSvc.GetAddress(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, addressResponse{Address: addr})
}

func (h *CustomerHandler) UpsertAddress(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())
	var req addressRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	in := customerdomain.AddressInput{
		HouseBuilding: req.HouseBuilding,
		Street:        req.Street,
		Locality:      req.Locality,
		City:          req.City,
		State:         req.State,
		Pincode:       req.Pincode,
	}
	addr, err := h.CustomerSvc.UpsertAddress(r.Context(), user.ID, in, "")
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, addressResponse{Address: addr})
}

func (h *CustomerHandler) DeleteAddress(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())
	err := h.CustomerSvc.DeleteAddress(r.Context(), user.ID, "")
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *CustomerHandler) CheckServiceability(w http.ResponseWriter, r *http.Request) {
	pincode := r.PathValue("pincode")
	resp, err := h.CustomerSvc.CheckServiceability(r.Context(), pincode)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, serviceabilityResponse{Serviceability: resp})
}

// Admin service pincode management
func (h *CustomerHandler) AdminCreateServicePincode(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())
	var req servicePincodeRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	p, err := h.CustomerSvc.CreateServicePincode(r.Context(), customerdomain.ServicePincodeInput{Pincode: req.Pincode, Latitude: req.Latitude, Longitude: req.Longitude}, user.ID, "")
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, servicePincodeResponse{Pincode: p})
}

func (h *CustomerHandler) AdminListServicePincodes(w http.ResponseWriter, r *http.Request) {
	pincodes, err := h.CustomerSvc.ListServicePincodes(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, servicePincodeListResponse{Pincodes: pincodes})
}

func (h *CustomerHandler) AdminGetServicePincode(w http.ResponseWriter, r *http.Request) {
	pincode := r.PathValue("id")
	p, err := h.CustomerSvc.GetServicePincode(r.Context(), pincode)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, servicePincodeResponse{Pincode: p})
}

func (h *CustomerHandler) AdminUpdateServicePincode(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())
	pincode := r.PathValue("id")
	var req struct {
		Active    *bool    `json:"active"`
		Latitude  *float64 `json:"latitude,omitempty"`
		Longitude *float64 `json:"longitude,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	p, err := h.CustomerSvc.UpdateServicePincode(r.Context(), pincode, customerdomain.ServicePincodeUpdate{Active: req.Active, Latitude: req.Latitude, Longitude: req.Longitude}, user.ID, "")
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, servicePincodeResponse{Pincode: p})
}

func (h *CustomerHandler) AdminDeleteServicePincode(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())
	pincode := r.PathValue("id")
	err := h.CustomerSvc.DeleteServicePincode(r.Context(), pincode, user.ID, "")
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": "deactivated"})
}

func (h *CustomerHandler) AdminGetDeliveryRate(w http.ResponseWriter, r *http.Request) {
	rate, err := h.CustomerSvc.GetDeliveryRate(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"customer_delivery_rate_paise_per_km": rate})
}

func (h *CustomerHandler) AdminSetDeliveryRate(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())
	var req struct {
		Rate *int64 `json:"customer_delivery_rate_paise_per_km"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	if req.Rate == nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Delivery rate is required."))
		return
	}
	if err := h.CustomerSvc.SetDeliveryRate(r.Context(), *req.Rate, user.ID); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]int64{"customer_delivery_rate_paise_per_km": *req.Rate})
}

// Discovery endpoints
func (h *CustomerHandler) DiscoverVendors(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	params := discoverydomain.DiscoveryVendorParams{
		Query:           q.Get("q"),
		CustomerPincode: q.Get("customer_pincode"),
		CategoryID:      q.Get("category_id"),
		FulfilmentType:  q.Get("fulfilment_type"),
		Limit:           20,
	}

	if cursor := q.Get("cursor"); cursor != "" {
		params.Cursor = cursor
	}
	if limit := q.Get("limit"); limit != "" {
		if v, err := strconv.Atoi(limit); err == nil {
			params.Limit = v
		}
	}

	vendors, cursor, err := h.DiscoverySvc.DiscoverVendors(r.Context(), params)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, discoverVendorsResponse{Vendors: vendors, Cursor: cursor})
}

func (h *CustomerHandler) DiscoverProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	params := discoverydomain.DiscoveryProductParams{
		Query:           q.Get("q"),
		CategoryID:      q.Get("category_id"),
		CustomerPincode: q.Get("customer_pincode"),
		Limit:           20,
	}
	if cursor := q.Get("cursor"); cursor != "" {
		params.Cursor = cursor
	}
	if limit := q.Get("limit"); limit != "" {
		if v, err := strconv.Atoi(limit); err == nil {
			params.Limit = v
		}
	}

	products, cursor, err := h.DiscoverySvc.DiscoverProducts(r.Context(), params)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, discoverProductsResponse{Products: products, Cursor: cursor})
}

func (h *CustomerHandler) GetVendorProducts(w http.ResponseWriter, r *http.Request) {
	vendorID := r.PathValue("id")
	q := r.URL.Query()
	categoryID := q.Get("category_id")
	limit := 20
	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}
	cursor := q.Get("cursor")

	products, nextCursor, err := h.DiscoverySvc.GetVendorProducts(r.Context(), vendorID, categoryID, limit, cursor)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, vendorProductsResponse{Products: products, Cursor: nextCursor})
}

// Cart endpoints
func (h *CustomerHandler) ValidateCart(w http.ResponseWriter, r *http.Request) {
	var req cartValidateRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	resp, err := h.CartSvc.ValidateCart(r.Context(), req.Items)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, cartValidateResponse{Response: resp})
}

func (h *CustomerHandler) GetQuote(w http.ResponseWriter, r *http.Request) {
	var req cartQuoteRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	pincode := ""
	if req.FulfilmentType == "delivery" {
		user, _ := middleware.UserFromContext(r.Context())
		address, addressErr := h.CustomerSvc.GetAddress(r.Context(), user.ID)
		if addressErr != nil {
			httpxerrors.Write(w, r, addressErr)
			return
		}
		pincode = address.Pincode
	}
	resp, err := h.CartSvc.GetQuote(r.Context(), req.Items, req.FulfilmentType, pincode)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, cartQuoteResponse{Response: resp})
}
