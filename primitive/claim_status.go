package primitive

type ClaimStatus string

const (
	ClaimStatusClaimed  ClaimStatus = "CLAIMED"
	ClaimStatusRedeemed ClaimStatus = "REDEEMED"
)
