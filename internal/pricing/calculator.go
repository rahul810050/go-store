package pricing


func CalculatePrice(input PriceInput) (PriceResult, error) {
	if input.ProductID <= 0 {
		return PriceResult{}, ErrInvalidProductID
	}
	if input.BasePrice < 0 {
		return PriceResult{}, ErrInvalidBasePrice
	}
	result := PriceResult{
		ProductID: input.ProductID,
		BasePrice: input.BasePrice,
		FinalPrice: input.BasePrice,
	}

	var bestDiscount int64
	var bestCampaign *CampaignDiscount

	for i := range input.Campaigns {
		campaign := input.Campaigns[i]

		if campaign.CampaignID <= 0 {
			return PriceResult{}, ErrInvalidCampaignID
		}
		if campaign.DiscountValue <= 0 {
			return PriceResult{}, ErrInvalidDiscount
		}

		var discountAmount int64

		switch campaign.DiscountType {
		case "percentage":
			if campaign.DiscountValue > 100 {
				return PriceResult{}, ErrInvalidDiscount
			}
			discountAmount = (input.BasePrice/100)*campaign.DiscountValue + 
							((input.BasePrice%100)*campaign.DiscountValue+50)/100
		case "fixed":
			discountAmount = campaign.DiscountValue
		default:
			return PriceResult{}, ErrInvalidDiscount
		}

		if discountAmount > input.BasePrice {
			discountAmount = input.BasePrice
		}
		if discountAmount <= 0 {
			continue
		}
		if bestCampaign == nil || discountAmount > bestDiscount {
			bestDiscount = discountAmount
			bestCampaign = &campaign
		}
	}

	if bestCampaign == nil {
		return result, nil
	}
	result.DiscountAmount = bestDiscount
	result.FinalPrice = input.BasePrice - bestDiscount
	result.AppliedCampaignID = &bestCampaign.CampaignID
	result.DiscountType = bestCampaign.DiscountType
	result.DiscountValue = bestCampaign.DiscountValue
	
	return result, nil
}