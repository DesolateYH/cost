package main

import (
	"context"
	"cost/dao/mysql"
	item "cost/kitex_gen/cost/item"
	"cost/pack"
)

// ItemServiceImpl implements the last service interface defined in the IDL.
type ItemServiceImpl struct{}

// GetItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) GetItem(ctx context.Context, req *item.GetItemReq) (resp *item.GetItemResp, err error) {
	i, err := mysql.GetItem(req.ItemId)
	if err != nil {
		return nil, err
	}
	return &item.GetItemResp{
		Item:     pack.Item(i),
		BaseResp: nil,
	}, nil
}

// CreateItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) CreateItem(ctx context.Context, item *item.Item) (err error) {
	// TODO: Your code here...
	return
}

// UpdateItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) UpdateItem(ctx context.Context, item *item.Item) (err error) {
	// TODO: Your code here...
	return
}

// DeleteItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) DeleteItem(ctx context.Context, itemId int32) (err error) {
	// TODO: Your code here...
	return
}
