package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"golang-learning/internal/domain/order"
	"golang-learning/internal/service"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	o, err := h.orderService.GetOrder(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, order.ErrOrderNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":         o.ID,
		"user_id":    o.UserID,
		"amount_jpy": o.AmountJPY,
		"created_at": o.CreatedAt,
	})
}

type createOrderRequest struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	AmountJPY int64  `json:"amount_jpy"`
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	o, err := h.orderService.CreateOrder(r.Context(), req.ID, req.UserID, req.AmountJPY)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":         o.ID,
		"user_id":    o.UserID,
		"amount_jpy": o.AmountJPY,
		"created_at": o.CreatedAt,
	})
}
