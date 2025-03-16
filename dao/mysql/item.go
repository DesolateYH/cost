package mysql

import (
	"cost/model"
	"github.com/DesolateYH/libary-yh-go/myerrors"
)

func CreateItem(item *model.Item) (*model.Item, error) {
	if err := GetClient().Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func ListItems() ([]*model.Item, error) {
	var items []*model.Item
	if err := GetClient().Find(&items).Error; err != nil {
		return nil, myerrors.WrapError(err)
	}
	return items, nil
}

func DeleteItem(ItemId int64) error {
	return GetClient().Where("id = ?", ItemId).Delete(&model.Item{}).Error
}

func UpdateItem(Item *model.Item) error {
	return GetClient().Updates(Item).Error
}

func GetItem(id int32) (*model.Item, error) {
	res := &model.Item{}
	if err := GetClient().First(res, id).Error; err != nil {
		return nil, myerrors.WrapError(err, myerrors.Field("id", id))
	}
	return res, nil
}
