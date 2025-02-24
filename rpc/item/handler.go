package main

import (
	"context"
	"cost/dao/mysql"
	item "cost/kitex_gen/cost/item"
	"cost/model"
	"cost/pack"
	"cost/utils"
)

// ItemServiceImpl implements the last service interface defined in the IDL.
type ItemServiceImpl struct{}

// GetItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) GetItem(ctx context.Context, req *item.GetItemReq) (resp *item.ItemResp, err error) {
	i, err := mysql.GetItem(req.ItemId)
	if err != nil {
		return nil, err
	}
	return &item.ItemResp{
		Item:     pack.Item(i),
		BaseResp: nil,
	}, nil
}

// CreateItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) CreateItem(ctx context.Context, reqItem *item.CreateItemReq) (resp *item.ItemResp, err error) {
	var columnName *int
	if err := mysql.CreateItem([]*model.Item{
		{
			Name:                     reqItem.Name,
			Category:                 reqItem.Category,
			BuyDate:                  utils.ConvertStringToTime(reqItem.BuyDate),
			BuyPrice:                 reqItem.BuyPrice,
			UsageFrequencyPeriodDay:  utils.ConvertInt32ToInt(reqItem.UsageFrequencyPeriodDay),
			UsageFrequencyPeriodTime: utils.ConvertInt32ToInt(reqItem.UsageFrequencyPeriodTime),
			ColumnName:               columnName,
		},
	}); err != nil {
		return nil, err
	}
	return &item.ItemResp{
		Item: pack.Item(&model.Item{
			Name:                     reqItem.Name,
			Category:                 reqItem.Category,
			BuyDate:                  utils.ConvertStringToTime(reqItem.BuyDate),
			BuyPrice:                 reqItem.BuyPrice,
			UsageFrequencyPeriodDay:  utils.ConvertInt32ToInt(reqItem.UsageFrequencyPeriodDay),
			UsageFrequencyPeriodTime: utils.ConvertInt32ToInt(reqItem.UsageFrequencyPeriodTime),
			ColumnName:               columnName,
		}),
		BaseResp: nil,
	}, nil
}

// UpdateItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) UpdateItem(ctx context.Context, item *item.UpdateItemReq) (err error) {
	// TODO: Your code here...
	return
}
