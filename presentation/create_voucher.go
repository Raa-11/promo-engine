package presentation

import (
	"encoding/json"
	"net/http"

	"promo-engine/business"
	"promo-engine/presentation/schema"
)

func (p *Presenter) createVoucher(w http.ResponseWriter, r *http.Request) {
	var req schema.CreateVoucherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	voucher, err := p.voucherService.CreateVoucher(r.Context(), business.CreateVoucherParams{
		Code:                 req.Code,
		DiscountType:         req.DiscountType,
		DiscountValue:        req.DiscountValue,
		MaxUses:              req.MaxUses,
		ExpiresAt:            req.ExpiresAt,
		MinTransactionAmount: req.MinTransactionAmount,
	})
	if err != nil {
		writeError(w, httpStatusFromErr(err), err.Error())
		return
	}

	writeSuccess(w, http.StatusCreated, schema.CreateVoucherResponse{
		Code:                 voucher.Code,
		DiscountType:         voucher.DiscountType,
		DiscountValue:        voucher.DiscountValue,
		MaxUses:              voucher.MaxUses,
		ExpiresAt:            voucher.ExpiresAt,
		MinTransactionAmount: voucher.MinTransactionAmount,
	})
}
