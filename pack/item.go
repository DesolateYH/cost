package pack

import (
	"cost/kitex_gen/cost/item"
	"cost/model"
	"github.com/samber/lo"
)

func Item(model *model.Item) *item.Item {
	if model == nil {
		return nil
	}

	name := model.Name
	category := model.Category

	buyPrice := model.BuyPrice
	usageFrequencyPeriodDay := model.UsageFrequencyPeriodDay
	usageFrequencyPeriodTime := model.UsageFrequencyPeriodTime
	updatedAt := model.UpdatedAt.Format("2006-01-02 15:04:05")
	createdAt := model.CreatedAt.Format("2006-01-02 15:04:05")

	packedItem := &item.Item{
		ItemId:                   int32(model.ItemID),
		Name:                     &name,
		Category:                 category,
		BuyPrice:                 buyPrice,
		UsageFrequencyPeriodDay:  usageFrequencyPeriodDay,
		UsageFrequencyPeriodTime: usageFrequencyPeriodTime,
		UpdatedAt:                &updatedAt,
		CreatedAt:                &createdAt,
	}

	if model.BuyDate != nil {
		packedItem.BuyDate = lo.ToPtr(model.BuyDate.Format("2006-01-02 15:04:05"))
	}

	return packedItem
}
