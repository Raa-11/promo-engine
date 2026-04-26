package presentation

import (
	"net/http"

	"promo-engine/presentation/schema"
)

func (p *Presenter) getSummary(w http.ResponseWriter, r *http.Request) {
	summaries, err := p.voucherService.GetSummary(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := make([]schema.VoucherSummaryResponse, len(summaries))
	for i, s := range summaries {
		resp[i] = schema.VoucherSummaryResponse{
			Code:                 s.Code,
			TotalClaims:          s.TotalClaims,
			TotalRedemptions:     s.TotalRedemptions,
			TotalDiscountGranted: s.TotalDiscountGranted,
			AvgTransactionAmount: s.AvgTransactionAmount,
		}
	}

	writeSuccess(w, http.StatusOK, resp)
}
