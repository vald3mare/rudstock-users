package users

import (
	"net/http"

	"github.com/vald3mare/rudstock-platform/httpx"
	"github.com/vald3mare/rudstock-users/internal/infrastructure/auth"
	"github.com/vald3mare/rudstock-users/internal/models"
)

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserIDFrom(r.Context())

	body, ok := readRequest[updateProfileRequest](w, r)
	if !ok {
		return
	}
	profile, err := h.svc.UpdateProfile(r.Context(), userID, models.UpdateProfileInput(*body))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toProfileResponse(profile, auth.AccountDetailsFrom(r.Context())))
}
