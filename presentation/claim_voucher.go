package presentation

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"promo-engine/presentation/schema"
)

func (p *Presenter) claimVoucher(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	var req schema.ClaimVoucherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	claim, err := p.voucherService.ClaimVoucher(r.Context(), code, req.UserID)
	if err != nil {
		writeError(w, httpStatusFromErr(err), err.Error())
		return
	}

	writeSuccess(w, http.StatusCreated, schema.ClaimVoucherResponse{
		UserID: claim.UserID,
		Code:   code,
		Status: string(claim.Status),
	})
}
