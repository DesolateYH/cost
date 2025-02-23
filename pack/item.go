package pack

import (
	"cost/kitex_gen/cost/item"
	"cost/model"
)

func Item(model *model.Item) *item.Item {
	if model == nil {
		return nil
	}

	name := model.Name
	category := model.Category
	buyDate := model.BuyDate.Format("2006-01-02 15:04:05")
	buyPrice := model.BuyPrice
	usageFrequencyPeriodDay := int32(model.UsageFrequencyPeriodDay)
	usageFrequencyPeriodTime := int32(model.UsageFrequencyPeriodTime)
	columnName := int32(model.ColumnName)
	updatedAt := model.UpdatedAt.Format("2006-01-02 15:04:05")
	createdAt := model.CreatedAt.Format("2006-01-02 15:04:05")

	return &item.Item{
		ItemId:                   int32(model.ItemID),
		Name:                     &name,
		Category:                 &category,
		BuyDate:                  &buyDate,
		BuyPrice:                 &buyPrice,
		UsageFrequencyPeriodDay:  &usageFrequencyPeriodDay,
		UsageFrequencyPeriodTime: &usageFrequencyPeriodTime,
		ColumnName:               &columnName,
		UpdatedAt:                &updatedAt,
		CreatedAt:                &createdAt,
	}
}
