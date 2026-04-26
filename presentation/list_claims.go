package presentation

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"promo-engine/business"
	"promo-engine/presentation/schema"
)

func (p *Presenter) listClaims(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	page := 1
	if v := r.URL.Query().Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}

	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}

	var status *string
	if v := r.URL.Query().Get("status"); v != "" {
		upper := strings.ToUpper(v)
		status = &upper
	}

	claims, total, err := p.voucherService.ListClaims(r.Context(), code, business.ClaimFilter{
		Status: status,
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		writeError(w, httpStatusFromErr(err), err.Error())
		return
	}

	data := make([]schema.ClaimResponse, len(claims))
	for i, c := range claims {
		data[i] = schema.ClaimResponse{
			ID:        c.ID,
			VoucherID: c.VoucherID,
			UserID:    c.UserID,
			Status:    string(c.Status),
			ClaimedAt: c.ClaimedAt,
		}
		if c.OriginalAmount.Valid {
			v := c.OriginalAmount.Float64
			data[i].OriginalAmount = &v
		}
		if c.DiscountApplied.Valid {
			v := c.DiscountApplied.Float64
			data[i].DiscountApplied = &v
		}
		if c.FinalAmount.Valid {
			v := c.FinalAmount.Float64
			data[i].FinalAmount = &v
		}
		if c.RedeemedAt.Valid {
			v := c.RedeemedAt.Time
			data[i].RedeemedAt = &v
		}
	}

	writeSuccess(w, http.StatusOK, schema.PaginatedClaimsResponse{
		Data:  data,
		Page:  page,
		Limit: limit,
		Total: total,
	})
}
