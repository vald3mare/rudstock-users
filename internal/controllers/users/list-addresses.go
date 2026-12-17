package users

import (
	"net/http"

	"github.com/vald3mare/rudstock-platform/httpx"
	"github.com/vald3mare/rudstock-users/internal/infrastructure/auth"
)

func (h *UserHandler) ListAddresses(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserIDFrom(r.Context())

	addresses, err := h.svc.ListAddresses(r.Context(), userID)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	response := make([]addressResponse, 0, len(addresses))
	for _, address := range addresses {
		response = append(response, addressResponse(address))
	}
	httpx.WriteJSON(w, r, http.StatusOK, response)
}
