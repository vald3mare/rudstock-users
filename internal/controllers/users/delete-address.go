package users

import (
	"net/http"

	"github.com/vald3mare/rudstock-platform/httpx"
	"github.com/vald3mare/rudstock-users/internal/infrastructure/auth"
)

func (h *UserHandler) DeleteAddress(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserIDFrom(r.Context())

	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	err = h.svc.DeleteAddress(r.Context(), userID, id)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
