package main

import (
	"context"
	"cost/dao/mysql"
	item "cost/kitex_gen/cost/item"
	"cost/model"
	"cost/pack"
	"cost/utils"
	"github.com/samber/lo"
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
		BaseResp: utils.GetSuccessBaseResp(),
	}, nil
}

// CreateItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) CreateItem(ctx context.Context, req *item.CreateItemReq) (r *item.ItemResp, err error) {
	buyDate, err := utils.ConvertStringToTime(req.BuyDate)
	if err != nil {
		return nil, err
	}
	createdItem, err := mysql.CreateItem(&model.Item{
		Name:                     req.Name,
		Category:                 req.Category,
		BuyDate:                  buyDate,
		BuyPrice:                 req.BuyPrice,
		UsageFrequencyPeriodDay:  req.UsageFrequencyPeriodDay,
		UsageFrequencyPeriodTime: req.UsageFrequencyPeriodTime,
	})
	if err != nil {
		return nil, err
	}
	return &item.ItemResp{
		Item:     pack.Item(createdItem),
		BaseResp: utils.GetSuccessBaseResp(),
	}, nil
}

// UpdateItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) UpdateItem(ctx context.Context, req *item.UpdateItemReq) (r *item.ItemResp, err error) {
	buyDate, err := utils.ConvertStringToTime(req.BuyDate)
	if err != nil {
		return nil, err
	}
	err = mysql.UpdateItem(&model.Item{
		ItemID:                   int(req.ItemId),
		Name:                     lo.FromPtr(req.Name),
		Category:                 req.Category,
		BuyDate:                  buyDate,
		BuyPrice:                 req.BuyPrice,
		UsageFrequencyPeriodDay:  req.UsageFrequencyPeriodDay,
		UsageFrequencyPeriodTime: req.UsageFrequencyPeriodTime,
	})
	if err != nil {
		return nil, err
	}
	return &item.ItemResp{
		BaseResp: utils.GetSuccessBaseResp(),
	}, nil
}

// ListItems implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) ListItems(ctx context.Context, req *item.ListItemsReq) (resp *item.ListItemsResp, err error) {
	items, err := mysql.ListItems()
	if err != nil {
		return nil, err
	}
	var packedItems []*item.Item
	for _, i := range items {
		packedItems = append(packedItems, pack.Item(i))
	}
	return &item.ListItemsResp{
		Items:    packedItems,
		BaseResp: utils.GetSuccessBaseResp(),
	}, nil
}
