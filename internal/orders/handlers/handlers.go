package handlers

import (
	json "backend_go_course/internal/json"
	models "backend_go_course/internal/orders"
	"backend_go_course/internal/orders/services"
	"log/slog"
	"net/http"
)

type Handler struct {
	service services.OrderServiceInterface
}

func New(service services.OrderServiceInterface) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var tempOrder models.CreateOrderParams

	if err := json.Read(r, &tempOrder); err != nil {
		slog.Error("failed to create order")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createdOrder, err := h.service.PlaceOrder(r.Context(), tempOrder)
	if err != nil {
		slog.Error("failed to create order")
		
		if err == services.ErrProductNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
			return	
		}

		if err == services.ErrProductNoStock {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusCreated, createdOrder)
}
