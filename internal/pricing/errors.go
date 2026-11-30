package pricing

import "errors"

var (
	ErrInvalidProductID  = errors.New("invalid product ID")
	ErrInvalidBasePrice  = errors.New("invalid base price")
	ErrInvalidCampaignID = errors.New("invalid campaign ID")
	ErrInvalidDiscount   = errors.New("invalid discount")
)