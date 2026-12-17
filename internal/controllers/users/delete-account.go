package users

import (
	"net/http"

	"github.com/vald3mare/rudstock-users/internal/infrastructure/auth"
)

func (h *UserHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserIDFrom(r.Context())

	body, ok := readRequest[deleteAccountRequest](w, r)
	if !ok {
		return
	}
	err := h.svc.DeleteAccount(r.Context(), userID, body.Password)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
