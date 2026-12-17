package users

import (
	"net/http"

	"github.com/vald3mare/rudstock-users/internal/infrastructure/auth"
	"github.com/vald3mare/rudstock-users/internal/models"
)

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserIDFrom(r.Context())

	body, ok := readRequest[changePasswordRequest](w, r)
	if !ok {
		return
	}
	err := h.svc.ChangePassword(r.Context(), userID, models.ChangePasswordInput{
		OldPassword: body.OldPassword,
		NewPassword: body.NewPassword,
	})
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
