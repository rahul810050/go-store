package pricing

type PriceInput struct {
	ProductID  int64
	BasePrice  int64
	Campaigns  []CampaignDiscount
}

type CampaignDiscount struct {
	CampaignID    int64
	DiscountType  string 
	DiscountValue int64
}

type PriceResult struct {
	ProductID          int64
	BasePrice         int64
	FinalPrice        int64
	DiscountAmount    int64
	AppliedCampaignID *int64
	DiscountType      string
	DiscountValue     int64
}

type ProductPriceData struct {
	ProductID int64
	BasePrice int64
}