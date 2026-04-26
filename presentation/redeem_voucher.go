package presentation

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"promo-engine/presentation/schema"
)

func (p *Presenter) redeemVoucher(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	var req schema.RedeemVoucherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := p.voucherService.RedeemVoucher(r.Context(), code, req.UserID, req.TransactionAmount)
	if err != nil {
		writeError(w, httpStatusFromErr(err), err.Error())
		return
	}

	writeSuccess(w, http.StatusOK, schema.RedeemResponse{
		OriginalAmount:  result.OriginalAmount,
		DiscountApplied: result.DiscountApplied,
		FinalAmount:     result.FinalAmount,
	})
}
