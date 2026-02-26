package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"golang-learning/internal/domain/product"
	"golang-learning/internal/service"
)

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	p, err := h.productService.GetProduct(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, product.ErrProductNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":        p.ID,
		"name":      p.Name,
		"price_jpy": p.PriceJPY,
	})
}

type createProductRequest struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	PriceJPY int64  `json:"price_jpy"`
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	p, err := h.productService.CreateProduct(r.Context(), req.ID, req.Name, req.PriceJPY)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":        p.ID,
		"name":      p.Name,
		"price_jpy": p.PriceJPY,
	})
}
