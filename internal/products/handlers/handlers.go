package products

import (
	"backend_go_course/internal/json"
	services "backend_go_course/internal/products/services"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service services.ServiceInterface
}

// constrututor -> Sevice é injetado como dependencia.
func New(service services.ServiceInterface) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		slog.Error("failed to list products")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, products)
}

func (h *Handler) FindProductById(w http.ResponseWriter, r *http.Request) {
	productId, err := strconv.Atoi(chi.URLParam(r, "id"))

	if err != nil {
		slog.Error("failed to get product")
		http.Error(w, "Product ID not found", http.StatusBadRequest)
		return
	}

	product, err := h.service.FindProductById(r.Context(), int64(productId))

	if err != nil {
		slog.Error("failed to get product")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, product)
}
