package users

import (
	"net/http"

	"github.com/vald3mare/rudstock-platform/httpx"
	"github.com/vald3mare/rudstock-users/internal/infrastructure/auth"
	"github.com/vald3mare/rudstock-users/internal/models"
)

func (h *UserHandler) CreateAddress(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserIDFrom(r.Context())

	body, ok := readRequest[createAddressRequest](w, r)
	if !ok {
		return
	}
	id, err := h.svc.CreateAddress(r.Context(), userID, models.CreateAddressInput(*body))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, createAddressResponse{AddressID: id})
}
