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
func (s *ItemServiceImpl) GetItem(ctx context.Context, req *item.GetItemReq) (r *item.ItemResp, err error) {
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
func (s *ItemServiceImpl) CreateItem(ctx context.Context, req *item.CreateItemReq) (r *item.ItemResp, err error) {
	createdItem, err := mysql.CreateItem(&model.Item{
		Name:                     req.Name,
		Category:                 req.Category,
		BuyDate:                  utils.ConvertStringToTime(req.BuyDate),
		BuyPrice:                 req.BuyPrice,
		UsageFrequencyPeriodDay:  req.UsageFrequencyPeriodDay,
		UsageFrequencyPeriodTime: req.UsageFrequencyPeriodTime,
	})
	if err != nil {
		return nil, err
	}
	return &item.ItemResp{
		Item:     pack.Item(createdItem),
		BaseResp: nil,
	}, nil
}

// UpdateItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) UpdateItem(ctx context.Context, req *item.UpdateItemReq) (r *item.ItemResp, err error) {
	// TODO: Your code here...
	return
}
