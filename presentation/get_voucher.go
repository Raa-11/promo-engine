package presentation

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"promo-engine/presentation/schema"
)

func (p *Presenter) getVoucher(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	voucher, err := p.voucherService.GetVoucher(r.Context(), code)
	if err != nil {
		writeError(w, httpStatusFromErr(err), err.Error())
		return
	}

	resp := schema.VoucherResponse{
		ID:                   voucher.ID,
		Code:                 voucher.Code,
		DiscountType:         voucher.DiscountType,
		DiscountValue:        voucher.DiscountValue,
		MaxUses:              voucher.MaxUses,
		ClaimCount:           voucher.ClaimCount,
		ExpiresAt:            voucher.ExpiresAt,
		MinTransactionAmount: voucher.MinTransactionAmount,
		CreatedAt:            voucher.CreatedAt,
	}
	if voucher.Remaining.Valid {
		v := voucher.Remaining.Int64
		resp.Remaining = &v
	}

	writeSuccess(w, http.StatusOK, resp)
}
