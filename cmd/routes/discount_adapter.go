package routes

import (
	"context"

	"github.com/rahul810050/go-store/internal/discounts"
	"github.com/rahul810050/go-store/internal/pricing"
)


type discountAdapter struct {
	service discounts.Service
}

func NewDiscountAdapter(service discounts.Service) pricing.DiscountProvider {
	return &discountAdapter{
		service: service,
	}
}

func (a *discountAdapter) GetEligibleDiscounts(ctx context.Context, productID int64) ([]pricing.CampaignDiscount, error) {
	campaigns, err := a.service.ListEligibleCampaignsByProduct(ctx, productID)
	if err != nil {
		return []pricing.CampaignDiscount{}, err
	}
	result := make([]pricing.CampaignDiscount, 0, len(campaigns))

	for _, campaign := range campaigns {
		result = append(result, pricing.CampaignDiscount{
			CampaignID:    campaign.ID,
			DiscountType:  campaign.DiscountType,
			DiscountValue: int64(campaign.DiscountValue),
		})
	}
	return result, nil
}

func (a *discountAdapter) GetEligibleDiscountsByProducts(ctx context.Context, productIDs []int64) (map[int64][]pricing.CampaignDiscount, error) {
	campaigns, err := a.service.ListEligibleCampaignsByProducts(ctx, productIDs)
	if err != nil {
		return nil, err
	}

	result := make(map[int64][]pricing.CampaignDiscount)

	for _, campaign := range campaigns {
		result[campaign.ProductID] = append(
			result[campaign.ProductID],
			pricing.CampaignDiscount{
				CampaignID:    campaign.CampaignID,
				DiscountType:  campaign.DiscountType,
				DiscountValue: int64(campaign.DiscountValue),
			},
		)
	}

	return result, nil
}