package primitive

type DiscountType string

const (
	DiscountTypeFlat    DiscountType = "flat"
	DiscountTypePercent DiscountType = "percent"
)

func (d DiscountType) Valid() bool {
	return d == DiscountTypeFlat || d == DiscountTypePercent
}
